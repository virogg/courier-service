package mappers

import (
	"service-courier/internal/domain/entities"
	"service-courier/internal/infrastructure/transport/dto"
)

func CourierToResponse(c *entities.Courier) dto.CourierResponse {
	return dto.CourierResponse{
		ID:            c.ID,
		Name:          c.Name,
		Phone:         c.Phone,
		Status:        c.Status.String(),
		TransportType: c.TransportType.String(),
	}
}
