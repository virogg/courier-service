package background

import (
	"context"
	"time"

	"service-courier/internal/domain/entities"
	"service-courier/internal/infrastructure/gateway/orders"
	"service-courier/internal/services/dto"
)

//go:generate mockgen -destination=internal/services/background_service/mocks/mock_courier_releaser.go -package=mocks ./internal/services/background_service courierReleaser
type courierReleaser interface {
	ReleaseOverdueCouriers(ctx context.Context) (int64, error)
}

//go:generate mockgen -destination=internal/services/background_service/mocks/mock_delivery_assigner.go -package=mocks ./internal/services/background_service deliveryAssigner
type deliveryAssigner interface {
	AssignCourier(ctx context.Context, req dto.AssignDeliveryInput) (*entities.Courier, *entities.Delivery, error)
}

//go:generate mockgen -destination=internal/services/background_service/mocks/mock_order_gateway.go -package=mocks ./internal/services/background_service orderGateway
type orderGateway interface {
	GetOrders(ctx context.Context, from time.Time) ([]orders.Order, error)
}

type timeProvider interface {
	Now() time.Time
}
