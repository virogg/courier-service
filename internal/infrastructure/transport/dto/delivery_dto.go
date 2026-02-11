package dto

type DeliveryAssignRequest struct {
	OrderID string `json:"order_id"`
}

type DeliveryUnassignRequest struct {
	OrderID string `json:"order_id"`
}

type DeliveryAssignResponse struct {
	CourierID        int64  `json:"courier_id"`
	OrderID          string `json:"order_id"`
	TransportType    string `json:"transport_type"`
	DeliveryDeadline string `json:"delivery_deadline"`
}

type DeliveryUnassignResponse struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CourierID int64  `json:"courier_id"`
}
