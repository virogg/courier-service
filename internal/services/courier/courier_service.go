package courier

import (
	"context"
	"errors"
	"fmt"

	"service-courier/internal/domain/entities"
	domainerr "service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/services/dto"
	svcerr "service-courier/internal/services/errors"
)

type CourierService struct {
	repo  courierRepository
	clock timeProvider
}

func NewCourierService(repo courierRepository, clock timeProvider) *CourierService {
	return &CourierService{
		repo:  repo,
		clock: clock,
	}
}

func (s *CourierService) CreateCourier(ctx context.Context, courierDTO dto.CreateCourierInput) (*entities.Courier, error) {
	now := s.clock.Now()

	courierStatus := vo.CourierStatusAvailable
	if courierDTO.Status != "" {
		courierStatus = vo.CourierStatus(courierDTO.Status)
	}

	transportType := vo.TransportOnFoot
	if courierDTO.TransportType != "" {
		transportType = vo.TransportType(courierDTO.TransportType)
	}

	courier := entities.NewCourier(
		courierDTO.Name,
		courierDTO.Phone,
		courierStatus,
		transportType,
		&now,
	)

	if err := courier.ValidateAll(); err != nil {
		return nil, fmt.Errorf("%w: %v", svcerr.ErrValidation, err)
	}

	if err := s.repo.Create(ctx, courier); err != nil {
		if errors.Is(err, domainerr.ErrCourierAlreadyExists) {
			return nil, fmt.Errorf("%w: courier with phone %s already exists", svcerr.ErrAlreadyExists, courierDTO.Phone)
		}
		return nil, fmt.Errorf("service error in `CreateCourier.Create`: %w", err)
	}

	return courier, nil
}

func (s *CourierService) GetCourier(ctx context.Context, id int64) (*entities.Courier, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: %v", svcerr.ErrInvalidInput, domainerr.ErrInvalidCourierID)
	}

	courier, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domainerr.ErrCourierNotFound) {
			return nil, fmt.Errorf("%w: courier with id=%d not found", svcerr.ErrNotFound, id)
		}
		return nil, fmt.Errorf("service error in `GetCourier.GetByID`: %w", err)
	}

	return courier, nil
}

func (s *CourierService) GetAll(ctx context.Context) ([]*entities.Courier, error) {
	couriers, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("service error in `GetAll`: %w", err)
	}
	return couriers, nil
}

func (s *CourierService) UpdateCourier(ctx context.Context, courierDTO dto.UpdateCourierInput) (*entities.Courier, error) {
	if courierDTO.ID <= 0 {
		return nil, fmt.Errorf("%w: %v", svcerr.ErrInvalidInput, domainerr.ErrInvalidCourierID)
	}

	courier, err := s.repo.GetByID(ctx, courierDTO.ID)
	if err != nil {
		if errors.Is(err, domainerr.ErrCourierNotFound) {
			return nil, fmt.Errorf("%w: courier with id=%d not found for update", svcerr.ErrNotFound, courierDTO.ID)
		}
		return nil, fmt.Errorf("service error in `UpdateCourier.GetByID`: %w", err)
	}

	if courierDTO.Name != nil {
		courier.Name = *courierDTO.Name
	}
	if courierDTO.Phone != nil {
		courier.Phone = *courierDTO.Phone
	}
	if courierDTO.Status != nil {
		courier.Status = vo.CourierStatus(*courierDTO.Status)
	}
	if courierDTO.TransportType != nil {
		courier.TransportType = vo.TransportType(*courierDTO.TransportType)
	}

	if err := courier.ValidateIfNotEmpty(); err != nil {
		return nil, fmt.Errorf("%w: %v", svcerr.ErrValidation, err)
	}

	if err := s.repo.Update(ctx, courier); err != nil {
		if errors.Is(err, domainerr.ErrCourierNotFound) {
			return nil, fmt.Errorf("%w: courier with id=%d not found during update", svcerr.ErrNotFound, courierDTO.ID)
		}
		if errors.Is(err, domainerr.ErrCourierNotFound) {
			return nil, fmt.Errorf("%w: phone already exists during courier update", svcerr.ErrAlreadyExists)
		}
		return nil, fmt.Errorf("service error in `UpdateCourier.Update`: %w", err)
	}

	return courier, nil
}

func (s *CourierService) DeleteCourier(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: %v", svcerr.ErrInvalidInput, domainerr.ErrInvalidCourierID)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, domainerr.ErrCourierNotFound) {
			return fmt.Errorf("%w: courier with id=%d not found for deletion", svcerr.ErrNotFound, id)
		}
		return fmt.Errorf("service error in `DeleteCourier`: %w", err)
	}

	return nil
}
