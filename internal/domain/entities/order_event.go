package entities

import (
	"time"

	vo "service-courier/internal/domain/valueobjects"
)

type Order struct {
	OrderID   string
	Status    vo.OrderStatus
	CreatedAt time.Time
}
