package dto

type CreateCourierInput struct {
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	Status        string `json:"status,omitempty"`
	TransportType string `json:"transport_type,omitempty"`
}

type UpdateCourierInput struct {
	ID            int64   `json:"id"`
	Name          *string `json:"name,omitempty"`
	Phone         *string `json:"phone,omitempty"`
	Status        *string `json:"status,omitempty"`
	TransportType *string `json:"transport_type,omitempty"`
}
