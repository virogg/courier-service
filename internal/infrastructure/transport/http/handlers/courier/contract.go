package courier

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/internal/services/dto"
)

//go:generate mockgen -destination=internal/infrastructure/transport/http/handlers/courier/mocks/mock_courier_service.go -package=mocks ./internal/infrastructure/transport/http/handlers/courier courierService
type courierService interface {
	CreateCourier(ctx context.Context, courier dto.CreateCourierInput) (*entities.Courier, error)
	GetCourier(ctx context.Context, id int64) (*entities.Courier, error)
	GetAll(ctx context.Context) ([]*entities.Courier, error)
	UpdateCourier(ctx context.Context, courier dto.UpdateCourierInput) (*entities.Courier, error)
	DeleteCourier(ctx context.Context, id int64) error
}
