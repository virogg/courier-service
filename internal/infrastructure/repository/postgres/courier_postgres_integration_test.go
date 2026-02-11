//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/stretchr/testify/require"

	"service-courier/internal/domain/entities"
	domainerr "service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/repository/postgres/test_helpers"
)

func TestCourierRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	testDB := test_helpers.SetupTestDatabase(t)
	defer testDB.Cleanup(t)

	c := trmpgx.DefaultCtxGetter
	courierRepo := NewCourierPostgresRepository(testDB.Pool, c)
	deliveryRepo := NewDeliveryPostgresRepository(testDB.Pool, c)
	ctx := context.Background()

	t.Run("Create and GetByID", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}

		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)
		require.NotZero(t, courier.ID)
		require.NotNil(t, courier.CreatedAt)

		found, err := courierRepo.GetByID(ctx, courier.ID)
		require.NoError(t, err)
		require.Equal(t, courier.ID, found.ID)
		require.Equal(t, courier.Name, found.Name)
		require.Equal(t, courier.Phone, found.Phone)
		require.Equal(t, courier.Status, found.Status)
		require.Equal(t, courier.TransportType, found.TransportType)
	})

	t.Run("Create with Duplicate Phone", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier1 := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}

		err := courierRepo.Create(ctx, courier1)
		require.NoError(t, err)

		courier2 := &entities.Courier{
			Name:          "Jane Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportCar,
		}

		err = courierRepo.Create(ctx, courier2)
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrCourierAlreadyExists)
	})

	t.Run("GetByID Not Found", func(t *testing.T) {
		testDB.TruncateTables(t)

		_, err := courierRepo.GetByID(ctx, 999)
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrCourierNotFound)
	})

	t.Run("Update", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}

		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)

		courier.Name = "John Updated"
		courier.Status = vo.CourierStatusBusy
		courier.TransportType = vo.TransportCar

		err = courierRepo.Update(ctx, courier)
		require.NoError(t, err)

		updated, err := courierRepo.GetByID(ctx, courier.ID)
		require.NoError(t, err)
		require.Equal(t, "John Updated", updated.Name)
		require.Equal(t, vo.CourierStatusBusy, updated.Status)
		require.Equal(t, vo.TransportCar, updated.TransportType)
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}

		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)

		err = courierRepo.UpdateStatus(ctx, courier.ID, vo.CourierStatusBusy)
		require.NoError(t, err)

		updated, err := courierRepo.GetByID(ctx, courier.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusBusy, updated.Status)
	})

	t.Run("FindAvailableCourier", func(t *testing.T) {
		testDB.TruncateTables(t)

		busyCourier := &entities.Courier{
			Name:          "Busy Courier",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, busyCourier)
		require.NoError(t, err)

		availableCourier := &entities.Courier{
			Name:          "Available Courier",
			Phone:         "+79991234568",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportCar,
		}
		err = courierRepo.Create(ctx, availableCourier)
		require.NoError(t, err)

		found, err := courierRepo.FindAvailableCourier(ctx)
		require.NoError(t, err)
		require.Equal(t, availableCourier.ID, found.ID)
		require.Equal(t, vo.CourierStatusAvailable, found.Status)
	})

	t.Run("FindAvailableCourier No Available", func(t *testing.T) {
		testDB.TruncateTables(t)

		busyCourier := &entities.Courier{
			Name:          "Busy Courier",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, busyCourier)
		require.NoError(t, err)

		_, err = courierRepo.FindAvailableCourier(ctx)
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrNoAvailableCouriers)
	})

	t.Run("GetAll", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier1 := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}
		courier2 := &entities.Courier{
			Name:          "Jane Doe",
			Phone:         "+79991234568",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportCar,
		}

		err := courierRepo.Create(ctx, courier1)
		require.NoError(t, err)
		err = courierRepo.Create(ctx, courier2)
		require.NoError(t, err)

		couriers, err := courierRepo.GetAll(ctx)
		require.NoError(t, err)
		require.Len(t, couriers, 2)
	})

	t.Run("Delete", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}

		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)

		err = courierRepo.Delete(ctx, courier.ID)
		require.NoError(t, err)

		_, err = courierRepo.GetByID(ctx, courier.ID)
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrCourierNotFound)
	})

	t.Run("ReleaseOverdueCouriers - Release busy couriers with expired deliveries", func(t *testing.T) {
		testDB.TruncateTables(t)

		busyCourier := &entities.Courier{
			Name:          "Busy Courier",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, busyCourier)
		require.NoError(t, err)

		expiredDelivery := entities.NewDelivery(
			busyCourier.ID,
			"ORDER-EXPIRED",
			time.Now().UTC().Add(-2*time.Hour),
			time.Now().UTC().Add(-1*time.Hour),
		)
		err = deliveryRepo.Create(ctx, expiredDelivery)
		require.NoError(t, err)

		releasedCount, err := courierRepo.ReleaseOverdueCouriers(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(1), releasedCount)

		updated, err := courierRepo.GetByID(ctx, busyCourier.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusAvailable, updated.Status)
	})

	t.Run("ReleaseOverdueCouriers - Do not release couriers with active deliveries", func(t *testing.T) {
		testDB.TruncateTables(t)

		busyCourier := &entities.Courier{
			Name:          "Busy Courier",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, busyCourier)
		require.NoError(t, err)

		activeDelivery := entities.NewDelivery(
			busyCourier.ID,
			"ORDER-ACTIVE",
			time.Now().UTC(),
			time.Now().UTC().Add(30*time.Minute),
		)
		err = deliveryRepo.Create(ctx, activeDelivery)
		require.NoError(t, err)

		releasedCount, err := courierRepo.ReleaseOverdueCouriers(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(0), releasedCount)

		updated, err := courierRepo.GetByID(ctx, busyCourier.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusBusy, updated.Status)
	})

	t.Run("ReleaseOverdueCouriers - Release multiple couriers", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier1 := &entities.Courier{
			Name:          "Courier 1",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, courier1)
		require.NoError(t, err)

		courier2 := &entities.Courier{
			Name:          "Courier 2",
			Phone:         "+79991234568",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportCar,
		}
		err = courierRepo.Create(ctx, courier2)
		require.NoError(t, err)

		expiredDelivery1 := entities.NewDelivery(
			courier1.ID,
			"ORDER-1",
			time.Now().UTC().Add(-2*time.Hour),
			time.Now().UTC().Add(-1*time.Hour),
		)
		err = deliveryRepo.Create(ctx, expiredDelivery1)
		require.NoError(t, err)

		expiredDelivery2 := entities.NewDelivery(
			courier2.ID,
			"ORDER-2",
			time.Now().UTC().Add(-2*time.Hour),
			time.Now().UTC().Add(-1*time.Hour),
		)
		err = deliveryRepo.Create(ctx, expiredDelivery2)
		require.NoError(t, err)

		releasedCount, err := courierRepo.ReleaseOverdueCouriers(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(2), releasedCount)

		updated1, err := courierRepo.GetByID(ctx, courier1.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusAvailable, updated1.Status)

		updated2, err := courierRepo.GetByID(ctx, courier2.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusAvailable, updated2.Status)
	})

	t.Run("ReleaseOverdueCouriers - Do not update already available couriers", func(t *testing.T) {
		testDB.TruncateTables(t)

		availableCourier := &entities.Courier{
			Name:          "Available Courier",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, availableCourier)
		require.NoError(t, err)

		expiredDelivery := entities.NewDelivery(
			availableCourier.ID,
			"ORDER-OLD",
			time.Now().UTC().Add(-2*time.Hour),
			time.Now().UTC().Add(-1*time.Hour),
		)
		err = deliveryRepo.Create(ctx, expiredDelivery)
		require.NoError(t, err)

		releasedCount, err := courierRepo.ReleaseOverdueCouriers(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(0), releasedCount)

		updated, err := courierRepo.GetByID(ctx, availableCourier.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusAvailable, updated.Status)
	})

	t.Run("ReleaseOverdueCouriers - No overdue deliveries", func(t *testing.T) {
		testDB.TruncateTables(t)

		busyCourier := &entities.Courier{
			Name:          "Busy Courier",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, busyCourier)
		require.NoError(t, err)

		releasedCount, err := courierRepo.ReleaseOverdueCouriers(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(0), releasedCount)

		updated, err := courierRepo.GetByID(ctx, busyCourier.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusBusy, updated.Status)
	})

	t.Run("ReleaseOverdueCouriers - Mixed scenario", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier1 := &entities.Courier{
			Name:          "Courier 1",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, courier1)
		require.NoError(t, err)

		expiredDelivery := entities.NewDelivery(
			courier1.ID,
			"ORDER-EXPIRED",
			time.Now().UTC().Add(-2*time.Hour),
			time.Now().UTC().Add(-1*time.Hour),
		)
		err = deliveryRepo.Create(ctx, expiredDelivery)
		require.NoError(t, err)

		courier2 := &entities.Courier{
			Name:          "Courier 2",
			Phone:         "+79991234568",
			Status:        vo.CourierStatusBusy,
			TransportType: vo.TransportCar,
		}
		err = courierRepo.Create(ctx, courier2)
		require.NoError(t, err)

		activeDelivery := entities.NewDelivery(
			courier2.ID,
			"ORDER-ACTIVE",
			time.Now().UTC(),
			time.Now().UTC().Add(30*time.Minute),
		)
		err = deliveryRepo.Create(ctx, activeDelivery)
		require.NoError(t, err)

		courier3 := &entities.Courier{
			Name:          "Courier 3",
			Phone:         "+79991234569",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportScooter,
		}
		err = courierRepo.Create(ctx, courier3)
		require.NoError(t, err)

		releasedCount, err := courierRepo.ReleaseOverdueCouriers(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(1), releasedCount)

		updated1, err := courierRepo.GetByID(ctx, courier1.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusAvailable, updated1.Status)

		updated2, err := courierRepo.GetByID(ctx, courier2.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusBusy, updated2.Status)

		updated3, err := courierRepo.GetByID(ctx, courier3.ID)
		require.NoError(t, err)
		require.Equal(t, vo.CourierStatusAvailable, updated3.Status)
	})
}
