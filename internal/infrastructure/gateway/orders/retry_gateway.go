package orders

import (
	"context"
	"time"

	vo "service-courier/internal/domain/valueobjects"
	"service-courier/pkg/config"
	"service-courier/pkg/logger"
	"service-courier/pkg/retry"
)

type GatewayWithRetry struct {
	gw       *Gateway
	executor *retry.Executor
	log      logger.Logger
}

func NewGatewayWithRetry(address string, retryConfig config.RetryConfig, log logger.Logger) (*GatewayWithRetry, error) {
	gw, err := NewGateway(address)
	if err != nil {
		return nil, err
	}

	cfg := retry.Config{
		MaxAttempts: retryConfig.MaxAttempts,
		Strategy:    retryConfig.GetStrategy(),
	}

	executor := retry.NewExecutor(cfg)

	return &GatewayWithRetry{
		gw:       gw,
		executor: executor,
		log:      log,
	}, nil
}

func (g *GatewayWithRetry) GetOrders(ctx context.Context, from time.Time) ([]Order, error) {
	return retry.ExecuteWithResult(ctx, g.executor, "GetOrders", func() ([]Order, error) {
		orders, err := g.gw.GetOrders(ctx, from)
		if err != nil {
			g.log.Warn("GetOrders failed, retrying...",
				logger.NewField("err", err),
				logger.NewField("from", from),
			)
		}

		return orders, err
	})
}

func (g *GatewayWithRetry) GetOrderStatus(ctx context.Context, orderID string) (vo.OrderStatus, error) {
	return retry.ExecuteWithResult(ctx, g.executor, "GetOrderStatus", func() (vo.OrderStatus, error) {
		orderStatus, err := g.gw.GetOrderStatus(ctx, orderID)
		if err != nil {
			g.log.Warn("GetOrderStatus failed, retrying...",
				logger.NewField("err", err),
				logger.NewField("order_id", orderID),
			)
		}

		return orderStatus, err
	})
}

func (g *GatewayWithRetry) Close() error {
	if g.gw.conn != nil {
		return g.gw.conn.Close()
	}
	return nil
}
