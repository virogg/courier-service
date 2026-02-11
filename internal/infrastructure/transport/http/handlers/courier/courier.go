package courier

type CourierHandler struct {
	service courierService
}

func NewCourierHandler(service courierService) *CourierHandler {
	return &CourierHandler{service: service}
}
