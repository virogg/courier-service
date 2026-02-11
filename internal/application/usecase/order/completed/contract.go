package completed

import (
	"context"

	"service-courier/internal/domain/entities"
)

type deliveryCompleter interface {
	CompleteCourier(ctx context.Context, orderID string) (*entities.Delivery, error)
}
