package created

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/internal/services/dto"
)

type deliveryAssigner interface {
	AssignCourier(ctx context.Context, req dto.AssignDeliveryInput) (*entities.Courier, *entities.Delivery, error)
}
