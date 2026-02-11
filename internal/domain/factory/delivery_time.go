package factory

import (
	"time"

	vo "service-courier/internal/domain/valueobjects"
)

type Transport interface {
	GetDeliveryDuration() time.Duration
	GetType() vo.TransportType
}

type CarTransport struct{}

func (t *CarTransport) GetDeliveryDuration() time.Duration {
	return 5 * time.Minute
}

func (t *CarTransport) GetType() vo.TransportType {
	return vo.TransportCar
}

type ScooterTransport struct{}

func (t *ScooterTransport) GetDeliveryDuration() time.Duration {
	return 15 * time.Minute
}

func (t *ScooterTransport) GetType() vo.TransportType {
	return vo.TransportScooter
}

type OnFootTransport struct{}

func (t *OnFootTransport) GetDeliveryDuration() time.Duration {
	return 30 * time.Minute
}

func (t *OnFootTransport) GetType() vo.TransportType {
	return vo.TransportOnFoot
}

type DeliveryTimeFactory struct{}

func NewDeliveryTimeFactory() *DeliveryTimeFactory {
	return &DeliveryTimeFactory{}
}

func (f *DeliveryTimeFactory) CreateTransport(transportType vo.TransportType) Transport {
	switch transportType {
	case vo.TransportCar:
		return &CarTransport{}
	case vo.TransportScooter:
		return &ScooterTransport{}
	case vo.TransportOnFoot:
		return &OnFootTransport{}
	default:
		return &OnFootTransport{}
	}
}

func (f *DeliveryTimeFactory) CalculateDeadline(transportType vo.TransportType, assignedAt time.Time) time.Time {
	transport := f.CreateTransport(transportType)
	return assignedAt.Add(transport.GetDeliveryDuration())
}
