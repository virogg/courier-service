package mappers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
)

func TestCourierToResponse(t *testing.T) {
	f := func(courier *entities.Courier, expectedName, expectedPhone, expectedStatus, expectedTransport string) {
		t.Helper()

		response := CourierToResponse(courier)
		require.Equal(t, courier.ID, response.ID)
		require.Equal(t, expectedName, response.Name)
		require.Equal(t, expectedPhone, response.Phone)
		require.Equal(t, expectedStatus, response.Status)
		require.Equal(t, expectedTransport, response.TransportType)
	}

	now := time.Now().UTC()

	f(&entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}, "John Doe", "+79991234567", "available", "on_foot")

	f(&entities.Courier{
		ID:            2,
		Name:          "Jane Smith",
		Phone:         "+79991234568",
		Status:        vo.CourierStatusBusy,
		TransportType: vo.TransportCar,
		CreatedAt:     &now,
	}, "Jane Smith", "+79991234568", "busy", "car")

	f(&entities.Courier{
		ID:            3,
		Name:          "Bob Johnson",
		Phone:         "+79991234569",
		Status:        vo.CourierStatusPaused,
		TransportType: vo.TransportScooter,
		CreatedAt:     &now,
	}, "Bob Johnson", "+79991234569", "paused", "scooter")
}
