package delivery

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/internal/services/dto"
)

//go:generate mockgen -destination=internal/infrastructure/transport/http/handlers/delivery/mocks/mock_delivery_service.go -package=mocks ./internal/infrastructure/transport/http/handlers/delivery deliveryService
type deliveryService interface {
	AssignCourier(ctx context.Context, req dto.AssignDeliveryInput) (*entities.Courier, *entities.Delivery, error)
	UnassignCourier(ctx context.Context, req dto.UnassignDeliveryInput) (*entities.Delivery, error)
}
