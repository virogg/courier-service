package courier

import (
	"context"
	"time"

	"service-courier/internal/domain/entities"
)

//go:generate mockgen -destination=internal/services/courier_service/mocks/mock_courier_repo.go -package=mocks ./internal/services/courier_service courierRepository
type courierRepository interface {
	Create(ctx context.Context, courier *entities.Courier) error
	GetByID(ctx context.Context, id int64) (*entities.Courier, error)
	GetAll(ctx context.Context) ([]*entities.Courier, error)
	Update(ctx context.Context, courier *entities.Courier) error
	Delete(ctx context.Context, id int64) error
}

type timeProvider interface {
	Now() time.Time
}
