package order

import (
	"context"
	"fmt"

	"service-courier/internal/domain/entities"
	"service-courier/pkg/logger"
)

type OrderEventService struct {
	usecaseFactory *OrderUsecaseFactory
	orderGW        orderGateway
	log            logger.Logger
}

func New(deliveryService deliveryService, gateway orderGateway, log logger.Logger) *OrderEventService {
	return &OrderEventService{
		usecaseFactory: NewOrderUsecaseFactory(deliveryService, log),
		orderGW:        gateway,
		log:            log,
	}
}

func (s *OrderEventService) Process(ctx context.Context, order entities.Order) error {
	s.log.Info("Processing order event",
		logger.NewField("order_id", order.OrderID),
		logger.NewField("status", order.Status.String()),
	)

	if !order.Status.IsValid() {
		s.log.Warn("Unknown order status, skipping",
			logger.NewField("order_id", order.OrderID),
			logger.NewField("status", order.Status.String()),
		)
		return nil
	}

	if s.orderGW != nil {
		currentStatus, err := s.orderGW.GetOrderStatus(ctx, order.OrderID)
		s.log.Info("Verifying order status via gateway",
			logger.NewField("order_id", order.OrderID),
		)
		if err != nil {
			s.log.Warn("Failed to verify order status via gateway",
				logger.NewField("order_id", order.OrderID),
				logger.NewField("error", err),
			)
		} else if currentStatus != order.Status {
			s.log.Info("Order status has changed since order was published, using current status",
				logger.NewField("order_id", order.OrderID),
				logger.NewField("event_status", order.Status.String()),
				logger.NewField("current_status", currentStatus.String()),
			)
			order.Status = currentStatus
		}
	}

	usecase, err := s.usecaseFactory.NewUsecase(order.Status)
	if err != nil {
		return fmt.Errorf("failed to get usecase: %w", err)
	}

	if err := usecase.Process(ctx, order); err != nil {
		return fmt.Errorf("failed to process order: %w", err)
	}

	return nil
}
