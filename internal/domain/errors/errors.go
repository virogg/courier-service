package errors

import "errors"

var (
	ErrInvalidCourierID      = errors.New("invalid courier ID")
	ErrNameMissing           = errors.New("name is required")
	ErrPhoneMissing          = errors.New("phone is required")
	ErrInvalidPhone          = errors.New("invalid phone")
	ErrInvalidStatus         = errors.New("invalid status")
	ErrInvalidTransportType  = errors.New("invalid transport type")
	ErrInvalidOrderID        = errors.New("invalid order ID")
	ErrOrderIDMissing        = errors.New("order ID is required")
	ErrNoAvailableCouriers   = errors.New("no available couriers")
	ErrDeliveryNotFound      = errors.New("delivery not found")
	ErrDeliveryAlreadyExists = errors.New("delivery already exists")

	ErrCourierAlreadyExists = errors.New("courier already exists")
	ErrCourierNotFound      = errors.New("courier not found")
)
