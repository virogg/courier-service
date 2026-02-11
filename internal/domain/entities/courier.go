package entities

import (
	"regexp"
	"time"

	domainerr "service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
)

type Courier struct {
	ID               int64
	Name             string
	Phone            string
	Status           vo.CourierStatus
	CreatedAt        *time.Time
	UpdatedAt        *time.Time
	TransportType    vo.TransportType
	AssignmentsCount int
}

func NewCourier(name, phone string, status vo.CourierStatus, transport vo.TransportType, now *time.Time) *Courier {
	return &Courier{
		Name:          name,
		Phone:         phone,
		Status:        status,
		CreatedAt:     now,
		UpdatedAt:     nil,
		TransportType: transport,
	}
}

func (c *Courier) ValidateAll() error {
	if c.Name == "" {
		return domainerr.ErrNameMissing
	}
	if err := validatePhone(c.Phone); err != nil {
		return err
	}
	if !c.Status.IsValid() {
		return domainerr.ErrInvalidStatus
	}
	if !c.TransportType.IsValid() {
		return domainerr.ErrInvalidTransportType
	}

	return nil
}

func (c *Courier) ValidateIfNotEmpty() error {
	if err := validatePhone(c.Phone); c.Phone != "" && err != nil {
		return err
	}
	if c.Status != "" && !c.Status.IsValid() {
		return domainerr.ErrInvalidStatus
	}
	if c.TransportType != "" && !c.TransportType.IsValid() {
		return domainerr.ErrInvalidTransportType
	}

	return nil
}

var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)

func validatePhone(phone string) error {
	switch {
	case phone == "":
		return domainerr.ErrPhoneMissing
	case !phoneRegex.MatchString(phone):
		return domainerr.ErrInvalidPhone
	default:
		return nil
	}
}
