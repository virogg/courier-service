package delivery

import (
	"context"
	"errors"
	"fmt"

	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"

	"service-courier/internal/domain/entities"
	domainerr "service-courier/internal/domain/errors"
	"service-courier/internal/domain/factory"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/services/dto"
	svcerr "service-courier/internal/services/errors"
)

type DeliveryService struct {
	txManager    *manager.Manager
	courierRepo  courierRepository
	deliveryRepo deliveryRepository
	timeFactory  *factory.DeliveryTimeFactory
	clock        timeProvider
}

func NewDeliveryService(
	txManager *manager.Manager,
	courierRepo courierRepository,
	deliveryRepo deliveryRepository,
	timeFactory *factory.DeliveryTimeFactory,
	clock timeProvider,
) *DeliveryService {
	return &DeliveryService{
		txManager:    txManager,
		courierRepo:  courierRepo,
		deliveryRepo: deliveryRepo,
		timeFactory:  timeFactory,
		clock:        clock,
	}
}

func (s *DeliveryService) AssignCourier(ctx context.Context, req dto.AssignDeliveryInput) (*entities.Courier, *entities.Delivery, error) {
	var courier *entities.Courier
	var delivery *entities.Delivery

	err := s.txManager.Do(ctx, func(ctx context.Context) error {
		var err error
		courier, err = s.courierRepo.FindAvailableCourier(ctx)
		if err != nil {
			if errors.Is(err, domainerr.ErrNoAvailableCouriers) {
				return fmt.Errorf("%w: no available couriers for order %s", svcerr.ErrNoAvailableCouriers, req.OrderID)
			}
			return fmt.Errorf("service error in `AssignCourier.FindAvailableCourier`: %w", err)
		}

		assignedAt := s.clock.Now()
		deadline := s.timeFactory.CalculateDeadline(courier.TransportType, assignedAt)

		delivery = entities.NewDelivery(courier.ID, req.OrderID, assignedAt, deadline)
		if err := delivery.Validate(); err != nil {
			return fmt.Errorf("%w: %v", svcerr.ErrValidation, err)
		}

		if err := s.deliveryRepo.Create(ctx, delivery); err != nil {
			if errors.Is(err, domainerr.ErrDeliveryAlreadyExists) {
				return fmt.Errorf("%w: delivery for order %s already exists", svcerr.ErrAlreadyExists, req.OrderID)

			}
			return fmt.Errorf("service error in `AssignCourier.CreateDelivery`: %w", err)
		}

		if err := s.courierRepo.IncrementAssignmentsCount(ctx, courier.ID); err != nil {
			return fmt.Errorf("service error in `AssignCourier.IncrementAssignmentsCount`: %w", err)
		}

		if err := s.courierRepo.UpdateStatus(ctx, courier.ID, vo.CourierStatusBusy); err != nil {
			return fmt.Errorf("service error in `AssignCourier.UpdateCourierStatus`: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	return courier, delivery, nil
}

func (s *DeliveryService) UnassignCourier(ctx context.Context, req dto.UnassignDeliveryInput) (*entities.Delivery, error) {
	var delivery *entities.Delivery

	err := s.txManager.Do(ctx, func(ctx context.Context) error {
		var err error
		delivery, err = s.deliveryRepo.GetByOrderID(ctx, req.OrderID)
		if err != nil {
			if errors.Is(err, domainerr.ErrDeliveryNotFound) {
				return fmt.Errorf("%w: delivery for order %s not found", svcerr.ErrNotFound, req.OrderID)
			}
			return fmt.Errorf("service error in `UnassignCourier.GetByOrderID`: %w", err)
		}

		if err := s.deliveryRepo.DeleteByOrderID(ctx, req.OrderID); err != nil {
			return fmt.Errorf("service error in `UnassignCourier.DeleteByOrderID`: %w", err)
		}

		if err := s.courierRepo.UpdateStatus(ctx, delivery.CourierID, vo.CourierStatusAvailable); err != nil {
			return fmt.Errorf("service error in `UnassignCourier.UpdateCourierStatus`: %w", err)

		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return delivery, nil
}

func (s *DeliveryService) CompleteCourier(ctx context.Context, orderID string) (*entities.Delivery, error) {
	var delivery *entities.Delivery

	err := s.txManager.Do(ctx, func(ctx context.Context) error {
		var err error
		delivery, err = s.deliveryRepo.GetByOrderID(ctx, orderID)
		if err != nil {
			if errors.Is(err, domainerr.ErrDeliveryNotFound) {
				return fmt.Errorf("%w: delivery for order %s not found", svcerr.ErrNotFound, orderID)
			}
			return fmt.Errorf("service error in `CompleteCourier.GetByOrderID`: %w", err)
		}

		if err := s.courierRepo.UpdateStatus(ctx, delivery.CourierID, vo.CourierStatusAvailable); err != nil {
			return fmt.Errorf("service error in `CompleteCourier.UpdateCourierStatus`: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return delivery, nil
}
