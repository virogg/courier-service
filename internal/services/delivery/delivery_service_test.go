package delivery

import (
	"context"
	"testing"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/pashagolub/pgxmock/v2"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"service-courier/internal/domain/entities"
	domainerr "service-courier/internal/domain/errors"
	"service-courier/internal/domain/factory"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/services/delivery/mocks"
	"service-courier/internal/services/dto"
	svcerr "service-courier/internal/services/errors"
	"service-courier/pkg/clock"
)

func setupDeliveryService(t *testing.T, ctrl *gomock.Controller) (*DeliveryService, *mocks.MockcourierRepository, *mocks.MockdeliveryRepository, pgxmock.PgxPoolIface) {
	t.Helper()

	mockCourierRepo := mocks.NewMockcourierRepository(ctrl)
	mockDeliveryRepo := mocks.NewMockdeliveryRepository(ctrl)

	mockPool, err := pgxmock.NewPool()
	require.NoError(t, err)

	txManager := manager.Must(trmpgx.NewDefaultFactory(mockPool))
	timeFactory := factory.NewDeliveryTimeFactory()
	clk := clock.NewFixed(time.Now().UTC())

	service := NewDeliveryService(txManager, mockCourierRepo, mockDeliveryRepo, timeFactory, clk)

	return service, mockCourierRepo, mockDeliveryRepo, mockPool
}

func TestAssignCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service, mockCourierRepo, mockDeliveryRepo, mockPool := setupDeliveryService(t, ctrl)
	ctx := context.Background()

	f := func(orderID string, transportType vo.TransportType) {
		t.Helper()

		now := time.Now().UTC()
		availableCourier := &entities.Courier{
			ID:            1,
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: transportType,
			CreatedAt:     &now,
		}

		mockPool.ExpectBegin()
		mockCourierRepo.
			EXPECT().
			FindAvailableCourier(gomock.Any()).
			Return(availableCourier, nil)
		mockDeliveryRepo.
			EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(nil)
		mockCourierRepo.
			EXPECT().
			IncrementAssignmentsCount(gomock.Any(), availableCourier.ID).
			Return(nil)
		mockCourierRepo.
			EXPECT().
			UpdateStatus(gomock.Any(), availableCourier.ID, vo.CourierStatusBusy).
			Return(nil)
		mockPool.ExpectCommit()

		courier, delivery, err := service.AssignCourier(ctx, dto.AssignDeliveryInput{OrderID: orderID})
		require.NoError(t, err)
		require.Equal(t, int64(1), courier.ID)
		require.Equal(t, orderID, delivery.OrderID)
		require.NoError(t, mockPool.ExpectationsWereMet())
	}

	f("ORDER-1", vo.TransportOnFoot)
	f("ORDER-2", vo.TransportScooter)
	f("ORDER-3", vo.TransportCar)
}

func TestAssignCourier_Failure_NoAvailableCouriers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service, mockCourierRepo, _, mockPool := setupDeliveryService(t, ctrl)
	ctx := context.Background()

	mockPool.ExpectBegin()
	mockCourierRepo.
		EXPECT().
		FindAvailableCourier(gomock.Any()).
		Return(nil, domainerr.ErrNoAvailableCouriers)
	mockPool.ExpectRollback()

	_, _, err := service.AssignCourier(ctx, dto.AssignDeliveryInput{OrderID: "ORDER-1"})

	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrNoAvailableCouriers)
	require.NoError(t, mockPool.ExpectationsWereMet())
}

func TestUnassignCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service, mockCourierRepo, mockDeliveryRepo, mockPool := setupDeliveryService(t, ctrl)
	ctx := context.Background()

	now := time.Now().UTC()
	existingDelivery := &entities.Delivery{
		ID:         1,
		Status:     vo.DeliveryStatusAssigned,
		CourierID:  1,
		OrderID:    "ORDER-123",
		AssignedAt: now,
		Deadline:   now.Add(30 * time.Minute),
	}

	mockPool.ExpectBegin()

	mockDeliveryRepo.
		EXPECT().
		GetByOrderID(gomock.Any(), "ORDER-123").
		Return(existingDelivery, nil)
	mockDeliveryRepo.
		EXPECT().
		DeleteByOrderID(gomock.Any(), "ORDER-123").
		Return(nil)
	mockCourierRepo.
		EXPECT().
		UpdateStatus(gomock.Any(), int64(1), vo.CourierStatusAvailable).
		Return(nil)

	mockPool.ExpectCommit()

	delivery, err := service.UnassignCourier(ctx, dto.UnassignDeliveryInput{OrderID: "ORDER-123"})
	require.NoError(t, err)
	require.Equal(t, "ORDER-123", delivery.OrderID)
	require.NoError(t, mockPool.ExpectationsWereMet())
}

func TestUnassignCourier_Failure_DeliveryNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service, _, mockDeliveryRepo, mockPool := setupDeliveryService(t, ctrl)
	ctx := context.Background()

	mockPool.ExpectBegin()
	mockDeliveryRepo.
		EXPECT().
		GetByOrderID(gomock.Any(), "ORDER-999").
		Return(nil, domainerr.ErrDeliveryNotFound)
	mockPool.ExpectRollback()

	_, err := service.UnassignCourier(ctx, dto.UnassignDeliveryInput{OrderID: "ORDER-999"})

	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrNotFound)
	require.NoError(t, mockPool.ExpectationsWereMet())
}
