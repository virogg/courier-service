package mappers

import (
	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/transport/dto"
)

func ToAssignResponse(c *entities.Courier, d *entities.Delivery) dto.DeliveryAssignResponse {
	return dto.DeliveryAssignResponse{
		CourierID:        d.CourierID,
		OrderID:          d.OrderID,
		TransportType:    c.TransportType.String(),
		DeliveryDeadline: d.Deadline.String(),
	}
}

func ToUnassignResponse(d *entities.Delivery) dto.DeliveryUnassignResponse {
	return dto.DeliveryUnassignResponse{
		OrderID:   d.OrderID,
		Status:    vo.DeliveryStatusUnassigned.String(),
		CourierID: d.CourierID,
	}
}
