package mappers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
)

func TestToAssignResponse(t *testing.T) {
	now := time.Now().UTC()
	deadline := now.Add(30 * time.Minute)

	courier := &entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusBusy,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}

	delivery := &entities.Delivery{
		ID:         1,
		Status:     vo.DeliveryStatusAssigned,
		CourierID:  courier.ID,
		OrderID:    "ORDER-123",
		AssignedAt: now,
		Deadline:   deadline,
	}

	response := ToAssignResponse(courier, delivery)
	require.Equal(t, delivery.CourierID, response.CourierID)
	require.Equal(t, delivery.OrderID, response.OrderID)
	require.Equal(t, courier.TransportType.String(), response.TransportType)
	require.Equal(t, deadline.String(), response.DeliveryDeadline)
}

func TestToAssignResponse_DifferentTransportTypes(t *testing.T) {
	f := func(transportType vo.TransportType, expectedTransportStr string) {
		t.Helper()

		now := time.Now().UTC()
		courier := &entities.Courier{
			ID:            1,
			TransportType: transportType,
		}
		delivery := &entities.Delivery{
			CourierID: 1,
			OrderID:   "ORDER-1",
			Deadline:  now,
		}

		response := ToAssignResponse(courier, delivery)
		require.Equal(t, expectedTransportStr, response.TransportType)
	}

	f(vo.TransportOnFoot, "on_foot")
	f(vo.TransportCar, "car")
	f(vo.TransportScooter, "scooter")
}

func TestToUnassignResponse(t *testing.T) {
	now := time.Now().UTC()

	delivery := &entities.Delivery{
		ID:         1,
		Status:     vo.DeliveryStatusAssigned,
		CourierID:  1,
		OrderID:    "ORDER-123",
		AssignedAt: now,
		Deadline:   now.Add(30 * time.Minute),
	}

	response := ToUnassignResponse(delivery)
	require.Equal(t, delivery.OrderID, response.OrderID)
	require.Equal(t, delivery.CourierID, response.CourierID)
	require.Equal(t, "unassigned", response.Status)
}
