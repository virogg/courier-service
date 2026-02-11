package order

import (
	"fmt"

	"service-courier/internal/application/usecase/order/cancelled"
	"service-courier/internal/application/usecase/order/completed"
	"service-courier/internal/application/usecase/order/created"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/pkg/logger"
)

type OrderUsecaseFactory struct {
	deliveryService deliveryService
	log             logger.Logger
}

func NewOrderUsecaseFactory(deliveryService deliveryService, log logger.Logger) *OrderUsecaseFactory {
	return &OrderUsecaseFactory{
		deliveryService: deliveryService,
		log:             log,
	}
}

func (f *OrderUsecaseFactory) NewUsecase(orderStatus vo.OrderStatus) (OrderUsecase, error) {
	switch orderStatus {
	case vo.OrderStatusCancelled:
		return cancelled.New(f.deliveryService, f.log), nil
	case vo.OrderStatusCompleted:
		return completed.New(f.deliveryService, f.log), nil
	case vo.OrderStatusCreated:
		return created.New(f.deliveryService, f.log), nil
	default:
		return nil, fmt.Errorf("no usecase found for status: %s", orderStatus)
	}
}
