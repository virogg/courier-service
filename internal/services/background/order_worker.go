package background

import (
	"context"
	"fmt"
	"sync"
	"time"

	"service-courier/internal/infrastructure/gateway/orders"
	"service-courier/internal/services/dto"
	"service-courier/pkg/logger"
)

const (
	defaultOrderPollingInterval = 5 * time.Second

	defaultMaxDelay     = 5 * time.Second
	defaultInitialDelay = 500 * time.Millisecond
	defaultWaitTime     = 30 * time.Second
)

type cursor struct {
	time time.Time
	mu   sync.RWMutex
}

func makeCursor(time time.Time) cursor {
	return cursor{
		time: time,
	}
}

func (c *cursor) update(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.time = t
}

func (c *cursor) getTime() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.time
}

type OrderWorker struct {
	orderGW          orderGateway
	deliveryAssigner deliveryAssigner
	interval         time.Duration
	log              logger.Logger
	cursor           cursor
	clock            timeProvider
}

func NewOrderWorker(log logger.Logger, orderGW orderGateway, deliveryAssigner deliveryAssigner, clock timeProvider) *OrderWorker {
	return &OrderWorker{
		orderGW:          orderGW,
		deliveryAssigner: deliveryAssigner,
		interval:         defaultOrderPollingInterval,
		log:              log,
		cursor:           makeCursor(clock.Now().Add(-defaultOrderPollingInterval)),
		clock:            clock,
	}
}

func (w *OrderWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.log.Info("Order worker started", logger.NewField("interval", w.interval))

	for {
		select {
		case <-ctx.Done():
			w.log.Info("Order worker stopped")
			return
		case <-ticker.C:
			w.processOrders(ctx)
		}
	}
}

func (w *OrderWorker) getOrdersWithRetry(ctx context.Context, from time.Time) ([]orders.Order, error) {
	waitCtx, cancel := context.WithTimeout(ctx, defaultWaitTime)
	defer cancel()

	var lastErr error
	cnt := 0
	delay := defaultInitialDelay
	for {
		if cnt > 0 {
			w.log.Warn("Retrying get orders",
				logger.NewField("attempt", cnt),
				logger.NewField("delay", delay),
			)
		}
		cnt++

		ordrs, err := w.orderGW.GetOrders(ctx, from)
		if err == nil {
			w.log.Info("Successfully got orders")
			return ordrs, nil
		} else {
			w.log.Warn("Failed to get orders", logger.NewField("attempt", cnt))
			w.log.Warn("Will retry after delay", logger.NewField("delay", delay))
			lastErr = err
		}

		select {
		case <-time.After(delay):
			delay *= 2
			if delay > defaultMaxDelay {
				delay = defaultMaxDelay
			}
		case <-waitCtx.Done():
			return nil, fmt.Errorf("failed to get orders: %w: GetOrders error: %w", waitCtx.Err(), lastErr)
		}
	}
}

func (w *OrderWorker) processOrders(ctx context.Context) {
	cursorTime := w.cursor.getTime()
	w.log.Debug("Fetching orders", logger.NewField("from", cursorTime))

	ordrs, err := w.getOrdersWithRetry(ctx, cursorTime)
	if err != nil {
		w.log.Error("Failed to fetch orders from order service", logger.NewField("error", err))
		return
	}

	if len(ordrs) == 0 {
		w.log.Debug("No new orders found")
		w.cursor.update(w.clock.Now().Add(-w.interval))
		return
	}

	w.log.Info("Fetched orders from order service", logger.NewField("count", len(ordrs)))

	var maxCreatedAt time.Time
	assignedCnt := 0

	for _, o := range ordrs {
		if o.CreatedAt.After(maxCreatedAt) {
			maxCreatedAt = o.CreatedAt
		}

		courier, delivery, err := w.deliveryAssigner.AssignCourier(ctx, dto.AssignDeliveryInput{OrderID: o.ID})
		if err != nil {
			w.log.Warn("Failed to assign courier for order",
				logger.NewField("order_id", o.ID),
				logger.NewField("error", err),
			)
			continue
		}

		w.log.Info("Assigned courier to order",
			logger.NewField("order_id", o.ID),
			logger.NewField("courier_id", courier.ID),
			logger.NewField("courier_name", courier.Name),
			logger.NewField("deadline", delivery.Deadline),
		)

		assignedCnt++
	}

	w.log.Info("Order processing completed",
		logger.NewField("total_orders", len(ordrs)),
		logger.NewField("assigned", assignedCnt),
	)

	if !maxCreatedAt.IsZero() {
		w.cursor.update(maxCreatedAt.Add(time.Nanosecond))
	}
}
