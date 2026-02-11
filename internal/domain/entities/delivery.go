package entities

import (
	"time"

	domainerr "service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
)

type Delivery struct {
	ID         int64
	Status     vo.DeliveryStatus
	CourierID  int64
	OrderID    string
	AssignedAt time.Time
	Deadline   time.Time
}

func NewDelivery(courierID int64, orderID string, assignedAt, deadline time.Time) *Delivery {
	return &Delivery{
		Status:     vo.DeliveryStatusAssigned,
		CourierID:  courierID,
		OrderID:    orderID,
		AssignedAt: assignedAt,
		Deadline:   deadline,
	}
}

func (d *Delivery) Validate() error {
	if d.CourierID <= 0 {
		return domainerr.ErrInvalidCourierID
	}

	if d.OrderID == "" {
		return domainerr.ErrOrderIDMissing
	}

	if len(d.OrderID) < 3 {
		return domainerr.ErrInvalidOrderID
	}

	if d.Deadline.Before(d.AssignedAt) {
		return domainerr.ErrInvalidOrderID
	}
	return nil
}
