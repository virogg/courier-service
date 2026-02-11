package delivery

import (
	"service-courier/internal/services/delivery"
)

type DeliveryHandler struct {
	deliveryService deliveryService
}

func NewDeliveryHandler(deliveryService *delivery.DeliveryService) *DeliveryHandler {
	return &DeliveryHandler{
		deliveryService: deliveryService,
	}
}
