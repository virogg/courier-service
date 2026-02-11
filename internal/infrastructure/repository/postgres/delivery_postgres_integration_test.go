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

func TestDeliveryRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	testDB := test_helpers.SetupTestDatabase(t)
	defer testDB.Cleanup(t)

	c := trmpgx.DefaultCtxGetter
	courierRepo := NewCourierPostgresRepository(testDB.Pool, c)
	deliveryRepo := NewDeliveryPostgresRepository(testDB.Pool, c)
	ctx := context.Background()

	t.Run("Create and GetByOrderID", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)

		now := time.Now().UTC()
		delivery := entities.NewDelivery(
			courier.ID,
			"ORDER-123",
			now,
			now.Add(30*time.Minute),
		)

		err = deliveryRepo.Create(ctx, delivery)
		require.NoError(t, err)
		require.NotZero(t, delivery.ID)

		found, err := deliveryRepo.GetByOrderID(ctx, "ORDER-123")
		require.NoError(t, err)
		require.Equal(t, delivery.ID, found.ID)
		require.Equal(t, delivery.OrderID, found.OrderID)
		require.Equal(t, delivery.CourierID, found.CourierID)
	})

	t.Run("Create with Duplicate OrderID", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)

		now := time.Now().UTC()
		delivery1 := entities.NewDelivery(
			courier.ID,
			"ORDER-123",
			now,
			now.Add(30*time.Minute),
		)

		err = deliveryRepo.Create(ctx, delivery1)
		require.NoError(t, err)

		delivery2 := entities.NewDelivery(
			courier.ID,
			"ORDER-123",
			now,
			now.Add(30*time.Minute),
		)

		err = deliveryRepo.Create(ctx, delivery2)
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrDeliveryAlreadyExists)
	})

	t.Run("GetByOrderID Not Found", func(t *testing.T) {
		testDB.TruncateTables(t)

		_, err := deliveryRepo.GetByOrderID(ctx, "ORDER-999")
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrDeliveryNotFound)
	})

	t.Run("DeleteByOrderID", func(t *testing.T) {
		testDB.TruncateTables(t)

		courier := &entities.Courier{
			Name:          "John Doe",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
		}
		err := courierRepo.Create(ctx, courier)
		require.NoError(t, err)

		now := time.Now().UTC()
		delivery := entities.NewDelivery(
			courier.ID,
			"ORDER-123",
			now,
			now.Add(30*time.Minute),
		)

		err = deliveryRepo.Create(ctx, delivery)
		require.NoError(t, err)

		err = deliveryRepo.DeleteByOrderID(ctx, "ORDER-123")
		require.NoError(t, err)

		_, err = deliveryRepo.GetByOrderID(ctx, "ORDER-123")
		require.Error(t, err)
		require.ErrorIs(t, err, domainerr.ErrDeliveryNotFound)
	})
}
