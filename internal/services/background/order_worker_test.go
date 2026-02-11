package background

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/gateway/orders"
	"service-courier/internal/services/background/mocks"
	"service-courier/internal/services/dto"
	"service-courier/pkg/clock"
	"service-courier/pkg/logger"
)

func newTestLogger() logger.Logger {
	log, _ := logger.New("test")
	return log
}

func TestOrderWorker_GetCursor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGateway := mocks.NewMockorderGateway(ctrl)
	mockDelivery := mocks.NewMockdeliveryAssigner(ctrl)
	clk := clock.NewFixed(time.Now().UTC())

	worker := NewOrderWorker(newTestLogger(), mockGateway, mockDelivery, clk)
	cursorTime := worker.cursor.getTime()

	assert.False(t, cursorTime.IsZero(), "cursor time should not be zero")
	assert.True(t, cursorTime.Before(time.Now()), "cursor time should be in the past")
}

func TestOrderWorker_UpdateCursor(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGateway := mocks.NewMockorderGateway(ctrl)
	mockDelivery := mocks.NewMockdeliveryAssigner(ctrl)
	clk := clock.NewFixed(time.Now().UTC())

	worker := NewOrderWorker(newTestLogger(), mockGateway, mockDelivery, clk)

	newTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	worker.cursor.update(newTime)

	assert.Equal(t, newTime, worker.cursor.getTime())
}

func TestOrderWorker_ProcessOrders_NoOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGateway := mocks.NewMockorderGateway(ctrl)
	mockDelivery := mocks.NewMockdeliveryAssigner(ctrl)
	clk := clock.NewFixed(time.Now().UTC())

	worker := NewOrderWorker(newTestLogger(), mockGateway, mockDelivery, clk)

	mockGateway.
		EXPECT().
		GetOrders(gomock.Any(), gomock.Any()).
		Return([]orders.Order{}, nil)

	mockDelivery.
		EXPECT().
		AssignCourier(gomock.Any(), gomock.Any()).
		Times(0)

	ctx := context.Background()
	worker.processOrders(ctx)
}

func TestOrderWorker_ProcessOrders_WithOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGateway := mocks.NewMockorderGateway(ctrl)
	mockDelivery := mocks.NewMockdeliveryAssigner(ctrl)
	clk := clock.NewFixed(time.Now().UTC())

	worker := NewOrderWorker(newTestLogger(), mockGateway, mockDelivery, clk)

	orders := []orders.Order{
		{ID: "order-1", CreatedAt: time.Now()},
		{ID: "order-2", CreatedAt: time.Now().Add(time.Second)},
	}

	courier := &entities.Courier{
		ID:            1,
		Name:          "Test Courier",
		Phone:         "+71234567890",
		Status:        vo.CourierStatusBusy,
		TransportType: vo.TransportCar,
	}

	delivery := &entities.Delivery{
		ID:        1,
		CourierID: 1,
		OrderID:   "order-1",
		Deadline:  time.Now().Add(5 * time.Minute),
	}

	mockGateway.
		EXPECT().
		GetOrders(gomock.Any(), gomock.Any()).
		Return(orders, nil)
	mockDelivery.
		EXPECT().
		AssignCourier(gomock.Any(), dto.AssignDeliveryInput{OrderID: "order-1"}).
		Return(courier, delivery, nil)
	mockDelivery.
		EXPECT().
		AssignCourier(gomock.Any(), dto.AssignDeliveryInput{OrderID: "order-2"}).
		Return(courier, delivery, nil)

	ctx := context.Background()
	worker.processOrders(ctx)
}

func TestOrderWorker_Start_GracefulShutdown(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGateway := mocks.NewMockorderGateway(ctrl)
	mockDelivery := mocks.NewMockdeliveryAssigner(ctrl)
	clk := clock.NewFixed(time.Now().UTC())

	worker := NewOrderWorker(newTestLogger(), mockGateway, mockDelivery, clk)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		worker.Start(ctx)
		close(done)
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop in time")
	}
}
