package courier

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"service-courier/internal/domain/entities"
	domainerr "service-courier/internal/domain/errors"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/services/courier/mocks"
	"service-courier/internal/services/dto"
	svcerr "service-courier/internal/services/errors"
	"service-courier/pkg/clock"
)

func TestCreateCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	f := func(req dto.CreateCourierInput, expectedStatus vo.CourierStatus, expectedTransport vo.TransportType) {
		t.Helper()

		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, courier *entities.Courier) error {
				require.Equal(t, req.Name, courier.Name)
				require.Equal(t, req.Phone, courier.Phone)
				require.Equal(t, expectedStatus, courier.Status)
				require.Equal(t, expectedTransport, courier.TransportType)
				courier.ID = 1
				return nil
			})

		courier, err := service.CreateCourier(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, courier)
		require.Equal(t, int64(1), courier.ID)
	}

	f(dto.CreateCourierInput{
		Name:  "John Doe",
		Phone: "+79991234567",
	}, vo.CourierStatusAvailable, vo.TransportOnFoot)

	f(dto.CreateCourierInput{
		Name:          "Jane Smith",
		Phone:         "+79991234568",
		Status:        vo.CourierStatusPaused.String(),
		TransportType: vo.TransportCar.String(),
	}, vo.CourierStatusPaused, vo.TransportCar)
}

func TestCreateCourier_Failure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	f := func(req dto.CreateCourierInput, expectedErr error) {
		t.Helper()

		courier, err := service.CreateCourier(ctx, req)
		require.Error(t, err)
		require.ErrorIs(t, err, expectedErr)
		require.Nil(t, courier)
	}

	f(dto.CreateCourierInput{Name: "", Phone: "+79991234567"}, svcerr.ErrValidation)

	f(dto.CreateCourierInput{Name: "John", Phone: ""}, svcerr.ErrValidation)

	f(dto.CreateCourierInput{Name: "John", Phone: "89991234567"}, svcerr.ErrValidation)
	f(dto.CreateCourierInput{Name: "John", Phone: "+7"}, svcerr.ErrValidation)
	f(dto.CreateCourierInput{Name: "John", Phone: "invalid"}, svcerr.ErrValidation)

	f(dto.CreateCourierInput{Name: "John", Phone: "+79991234567", Status: "invalid"}, svcerr.ErrValidation)

	f(dto.CreateCourierInput{Name: "John", Phone: "+79991234567", TransportType: "airplane"}, svcerr.ErrValidation)
}

func TestCreateCourier_RepositoryErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	req := dto.CreateCourierInput{Name: "John", Phone: "+79991234567"}

	mockRepo.
		EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(domainerr.ErrCourierAlreadyExists)

	courier, err := service.CreateCourier(ctx, req)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrAlreadyExists)
	require.Nil(t, courier)

	mockRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(errors.New("db error"))

	courier, err = service.CreateCourier(ctx, req)
	require.Error(t, err)
	require.Nil(t, courier)
}

func TestGetCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	now := time.Now().UTC()
	expectedCourier := &entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}

	mockRepo.
		EXPECT().
		GetByID(ctx, int64(1)).
		Return(expectedCourier, nil)

	courier, err := service.GetCourier(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, expectedCourier.ID, courier.ID)
}

func TestGetCourier_Failure_ZeroID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	var id int64 = 0
	courier, err := service.GetCourier(ctx, id)

	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrInvalidInput)
	require.Nil(t, courier)
}

func TestGetCourier_Failure_NegativeID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	var id int64 = -1
	courier, err := service.GetCourier(ctx, id)

	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrInvalidInput)
	require.Nil(t, courier)
}

func TestGetCourier_Failure_CourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	var id int64 = 999
	mockRepo.
		EXPECT().
		GetByID(ctx, int64(999)).
		Return(nil, domainerr.ErrCourierNotFound)

	courier, err := service.GetCourier(ctx, id)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrNotFound)
	require.Nil(t, courier)
}

func TestGetAll_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	f := func(expectedCount int) {
		t.Helper()

		now := time.Now().UTC()
		couriers := make([]*entities.Courier, expectedCount)
		for i := range expectedCount {
			couriers[i] = &entities.Courier{
				ID:            int64(i + 1),
				Name:          "Courier",
				Phone:         "+79991234567",
				Status:        vo.CourierStatusAvailable,
				TransportType: vo.TransportOnFoot,
				CreatedAt:     &now,
			}
		}

		mockRepo.
			EXPECT().
			GetAll(ctx).
			Return(couriers, nil)

		result, err := service.GetAll(ctx)
		require.NoError(t, err)
		require.Len(t, result, expectedCount)
	}

	f(0)
	f(2)
}

func TestGetAll_Failure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	mockRepo.
		EXPECT().
		GetAll(ctx).
		Return(nil, assert.AnError)

	couriers, err := service.GetAll(ctx)
	require.Error(t, err)
	require.Nil(t, couriers)
}

func TestUpdateCourier_Success_AllFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	now := time.Now().UTC()
	existingCourier := &entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}

	newName := "Jane Smith"
	newPhone := "+79991234568"
	newStatus := vo.CourierStatusBusy.String()
	newTransport := vo.TransportCar.String()
	req := dto.UpdateCourierInput{
		ID:            1,
		Name:          &newName,
		Phone:         &newPhone,
		Status:        &newStatus,
		TransportType: &newTransport,
	}

	mockRepo.
		EXPECT().
		GetByID(ctx, req.ID).
		Return(existingCourier, nil)
	mockRepo.
		EXPECT().
		Update(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, c *entities.Courier) error {
			require.Equal(t, newName, c.Name)
			require.Equal(t, newPhone, c.Phone)
			require.Equal(t, vo.CourierStatusBusy, c.Status)
			return nil
		})

	courier, err := service.UpdateCourier(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, courier)
}

func TestUpdateCourier_Success_OnlyStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	now := time.Now().UTC()
	existingCourier := &entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}

	newStatus := vo.CourierStatusBusy.String()
	req := dto.UpdateCourierInput{
		ID:     1,
		Status: &newStatus,
	}

	mockRepo.EXPECT().GetByID(ctx, req.ID).Return(existingCourier, nil)
	mockRepo.
		EXPECT().
		Update(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, c *entities.Courier) error {
			require.Equal(t, vo.CourierStatusBusy, c.Status)
			require.Equal(t, existingCourier.Name, c.Name)
			return nil
		})

	courier, err := service.UpdateCourier(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, courier)
}

func TestUpdateCourier_Failure_InvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	req := dto.UpdateCourierInput{ID: 0}
	courier, err := service.UpdateCourier(ctx, req)

	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrInvalidInput)
	require.Nil(t, courier)
}

func TestUpdateCourier_Failure_CourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	req := dto.UpdateCourierInput{ID: 999}
	mockRepo.
		EXPECT().
		GetByID(ctx, int64(999)).
		Return(nil, domainerr.ErrCourierNotFound)

	courier, err := service.UpdateCourier(ctx, req)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrNotFound)
	require.Nil(t, courier)
}

func TestUpdateCourier_Failure_InvalidPhone(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	now := time.Now().UTC()
	existingCourier := &entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}
	invalidPhone := "invalid"
	req := dto.UpdateCourierInput{ID: 1, Phone: &invalidPhone}
	mockRepo.
		EXPECT().
		GetByID(ctx, int64(1)).
		Return(existingCourier, nil)

	courier, err := service.UpdateCourier(ctx, req)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrValidation)
	require.Nil(t, courier)
}

func TestUpdateCourier_Failure_InvalidStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	now := time.Now().UTC()
	existingCourier := &entities.Courier{
		ID:            1,
		Name:          "John Doe",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}
	invalidStatus := "invalid_status"
	req := dto.UpdateCourierInput{ID: 1, Status: &invalidStatus}
	mockRepo.
		EXPECT().
		GetByID(ctx, int64(1)).
		Return(existingCourier, nil)

	courier, err := service.UpdateCourier(ctx, req)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrValidation)
	require.Nil(t, courier)
}

func TestDeleteCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	mockRepo.
		EXPECT().
		Delete(ctx, int64(1)).
		Return(nil)

	err := service.DeleteCourier(ctx, 1)
	require.NoError(t, err)
}

func TestDeleteCourier_Failure_ZeroID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	var id int64 = 0

	err := service.DeleteCourier(ctx, id)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrInvalidInput)
}

func TestDeleteCourier_Failure_NegativeID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	var id int64 = -1

	err := service.DeleteCourier(ctx, id)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrInvalidInput)
}

func TestDeleteCourier_Failure_CourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockcourierRepository(ctrl)
	clk := clock.NewFixed(time.Now().UTC())
	service := NewCourierService(mockRepo, clk)
	ctx := context.Background()

	var id int64 = 999
	mockRepo.
		EXPECT().
		Delete(ctx, int64(999)).
		Return(domainerr.ErrCourierNotFound)

	err := service.DeleteCourier(ctx, id)
	require.Error(t, err)
	require.ErrorIs(t, err, svcerr.ErrNotFound)
}
