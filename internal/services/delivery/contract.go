package delivery

import (
	"context"
	"time"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
)

//go:generate mockgen -destination=internal/services/delivery_service/mocks/mock_courier_repo.go -package=mocks ./internal/services/delivery_service courierRepository
type courierRepository interface {
	FindAvailableCourier(ctx context.Context) (*entities.Courier, error)
	UpdateStatus(ctx context.Context, courierID int64, status vo.CourierStatus) error
	GetByID(ctx context.Context, id int64) (*entities.Courier, error)
	IncrementAssignmentsCount(ctx context.Context, courierID int64) error
}

//go:generate mockgen -destination=internal/services/delivery_service/mocks/mock_delivery_repo.go -package=mocks ./internal/services/delivery_service deliveryRepository
type deliveryRepository interface {
	Create(ctx context.Context, delivery *entities.Delivery) error
	GetByOrderID(ctx context.Context, orderID string) (*entities.Delivery, error)
	DeleteByOrderID(ctx context.Context, orderID string) error
}

type timeProvider interface {
	Now() time.Time
}
