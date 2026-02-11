package mappers

import (
	"service-courier/internal/infrastructure/transport/dto"
	serviceDTO "service-courier/internal/services/dto"
)

func ToCreateCourierInput(dto dto.CourierCreateRequest) serviceDTO.CreateCourierInput {
	return serviceDTO.CreateCourierInput{
		Name:          dto.Name,
		Phone:         dto.Phone,
		Status:        dto.Status,
		TransportType: dto.TransportType,
	}
}

func ToUpdateCourierInput(dto dto.CourierUpdateRequest) serviceDTO.UpdateCourierInput {
	return serviceDTO.UpdateCourierInput{
		ID:            dto.ID,
		Name:          dto.Name,
		Phone:         dto.Phone,
		Status:        dto.Status,
		TransportType: dto.TransportType,
	}
}

func ToAssignDeliveryInput(dto dto.DeliveryAssignRequest) serviceDTO.AssignDeliveryInput {
	return serviceDTO.AssignDeliveryInput{OrderID: dto.OrderID}
}

func ToUnassignDeliveryInput(dto dto.DeliveryUnassignRequest) serviceDTO.UnassignDeliveryInput {
	return serviceDTO.UnassignDeliveryInput{OrderID: dto.OrderID}
}
