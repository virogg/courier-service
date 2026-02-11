package cancelled

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/internal/services/dto"
)

type deliveryUnassigner interface {
	UnassignCourier(ctx context.Context, req dto.UnassignDeliveryInput) (*entities.Delivery, error)
}
