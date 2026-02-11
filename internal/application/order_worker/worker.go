package order_worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/internal/domain/factory"
	"service-courier/internal/infrastructure/gateway/orders"
	pgrepo "service-courier/internal/infrastructure/repository/postgres"
	kafka "service-courier/internal/infrastructure/transport/kafka/order"
	"service-courier/internal/services/delivery"
	"service-courier/internal/services/order"
	"service-courier/pkg/clock"
	"service-courier/pkg/config"
	"service-courier/pkg/logger"
	"service-courier/pkg/postgres"
)

const (
	defaultConsumerWaitTime = 30 * time.Second
)

var ErrTimeout = errors.New("timeout")

type QueueWorker struct {
	pool          *pgxpool.Pool
	kafkaConsumer *kafka.Consumer
	orderGW       *orders.GatewayWithRetry
	log           logger.Logger
}

func New(ctx context.Context, cfg *config.Config, log logger.Logger) (*QueueWorker, error) {
	pool, err := postgres.NewPool(ctx, cfg.DB.GetDSN(), log)
	if err != nil {
		log.Error("Failed to connect to database", logger.NewField("error", err))
		return nil, err
	}

	c := trmpgx.DefaultCtxGetter
	trManager := manager.Must(trmpgx.NewDefaultFactory(pool))

	courierRepo := pgrepo.NewCourierPostgresRepository(pool, c)
	deliveryRepo := pgrepo.NewDeliveryPostgresRepository(pool, c)

	clk := clock.NewReal()
	timeFactory := factory.NewDeliveryTimeFactory()
	deliveryService := delivery.NewDeliveryService(trManager, courierRepo, deliveryRepo, timeFactory, clk)

	orderGW, err := orders.NewGatewayWithRetry(cfg.OrderServiceGRPCAddress, cfg.Retry, log)
	if err != nil {
		log.Error("Failed to connect to gRPC server", logger.NewField("error", err))
		return nil, err
	}
	log.Info("Successfully connected to gRPC server")

	orderEventService := order.New(deliveryService, orderGW, log)

	kafkaConsumer, err := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.ConsumerGroup,
		cfg.Kafka.Topic,
		orderEventService,
		log,
	)
	if err != nil {
		log.Error("unable to create kafka consumer group", logger.NewField("error", err))
		return nil, err
	}

	return &QueueWorker{
		pool:          pool,
		kafkaConsumer: kafkaConsumer,
		orderGW:       orderGW,
		log:           log,
	}, nil
}

func Must(ctx context.Context, cfg *config.Config, log logger.Logger) *QueueWorker {
	worker, err := New(ctx, cfg, log)
	if err != nil {
		panic(err)
	}
	return worker
}

func (w *QueueWorker) Run(ctx context.Context) error {
	if err := w.kafkaConsumer.Start(ctx); err != nil {
		w.log.Error("failed to start Kafka consumer", logger.NewField("error", err))
		return err
	}

	select {
	case <-w.kafkaConsumer.Ready():
		w.log.Info("Kafka consumer is ready")
	case <-time.After(defaultConsumerWaitTime):
		return fmt.Errorf("%w: waiting for kafka consumer to be ready", ErrTimeout)
	case <-ctx.Done():
		return ctx.Err()
	}

	w.log.Info("kafka worker started")

	<-ctx.Done()

	w.log.Info("shutting down worker application")
	return nil
}

func (w *QueueWorker) MustRun(ctx context.Context) {
	if err := w.Run(ctx); err != nil {
		w.log.Error("failed to run worker application", logger.NewField("error", err))
		panic(err)
	}
}

func (w *QueueWorker) Close() {
	w.log.Info("closing Kafka consumer")
	if w.kafkaConsumer != nil {
		if err := w.kafkaConsumer.Close(); err != nil {
			w.log.Error("failed to close Kafka consumer", logger.NewField("error", err))
		}
	}

	w.log.Info("closing gRPC connection to order service")
	if w.orderGW != nil {
		if err := w.orderGW.Close(); err != nil {
			w.log.Error("failed to close order service gateway", logger.NewField("error", err))
		}
	}

	w.log.Info("closing database connection pool")
	w.pool.Close()
}
