package order

import (
	"context"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/services/dto"
)

type orderGateway interface {
	GetOrderStatus(ctx context.Context, orderID string) (vo.OrderStatus, error)
}

type deliveryService interface {
	AssignCourier(ctx context.Context, req dto.AssignDeliveryInput) (*entities.Courier, *entities.Delivery, error)
	UnassignCourier(ctx context.Context, req dto.UnassignDeliveryInput) (*entities.Delivery, error)
	CompleteCourier(ctx context.Context, orderID string) (*entities.Delivery, error)
}

type OrderUsecase interface {
	Process(ctx context.Context, order entities.Order) error
}
