package dto

type AssignDeliveryInput struct {
	OrderID string `json:"order_id"`
}

type UnassignDeliveryInput struct {
	OrderID string `json:"order_id"`
}
