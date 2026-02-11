package courier

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"service-courier/internal/domain/entities"
	vo "service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/transport/dto"
	"service-courier/internal/infrastructure/transport/http/handlers/courier/mocks"
	"service-courier/internal/infrastructure/transport/mappers"
	svcerr "service-courier/internal/services/errors"
)

func TestCreateCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	now := time.Now().UTC()
	req := dto.CourierCreateRequest{Name: "John Doe", Phone: "+79991234567"}
	expectedCourier := &entities.Courier{
		ID:            1,
		Name:          req.Name,
		Phone:         req.Phone,
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}

	mockService.
		EXPECT().
		CreateCourier(gomock.Any(), mappers.ToCreateCourierInput(req)).
		Return(expectedCourier, nil)

	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPost, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateCourier(w, r)
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestCreateCourier_Failure_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	body := []byte("invalid")
	r := httptest.NewRequest(http.MethodPost, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateCourier_Failure_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	req := dto.CourierCreateRequest{Name: "John", Phone: "+79991234567"}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		CreateCourier(gomock.Any(), mappers.ToCreateCourierInput(req)).
		Return(nil, svcerr.ErrValidation)

	r := httptest.NewRequest(http.MethodPost, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateCourier_Failure_PhoneAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	req := dto.CourierCreateRequest{Name: "John", Phone: "+79991234567"}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		CreateCourier(gomock.Any(), mappers.ToCreateCourierInput(req)).
		Return(nil, svcerr.ErrAlreadyExists)

	r := httptest.NewRequest(http.MethodPost, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateCourier(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestGetCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	now := time.Now().UTC()
	expectedCourier := &entities.Courier{
		ID:            1,
		Name:          "John",
		Phone:         "+79991234567",
		Status:        vo.CourierStatusAvailable,
		TransportType: vo.TransportOnFoot,
		CreatedAt:     &now,
	}

	mockService.
		EXPECT().
		GetCourier(gomock.Any(), int64(1)).
		Return(expectedCourier, nil)

	r := httptest.NewRequest(http.MethodGet, "/couriers/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetCourier(w, r)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestGetCourier_Failure_InvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	r := httptest.NewRequest(http.MethodGet, "/couriers/abc", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetCourier_Failure_CourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	mockService.
		EXPECT().
		GetCourier(gomock.Any(), int64(999)).
		Return(nil, svcerr.ErrNotFound)

	r := httptest.NewRequest(http.MethodGet, "/couriers/999", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "999")
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetCourier(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetAllCouriers_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	now := time.Now().UTC()
	couriers := []*entities.Courier{
		{
			ID:            1,
			Name:          "John",
			Phone:         "+79991234567",
			Status:        vo.CourierStatusAvailable,
			TransportType: vo.TransportOnFoot,
			CreatedAt:     &now,
		},
	}

	mockService.
		EXPECT().
		GetAll(gomock.Any()).
		Return(couriers, nil)

	r := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	w := httptest.NewRecorder()

	handler.GetAllCouriers(w, r)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	now := time.Now().UTC()
	name := "John Updated"
	phone := "+79991234567"
	status := vo.CourierStatusBusy.String()
	transportType := vo.TransportCar.String()
	req := dto.CourierUpdateRequest{
		ID:            1,
		Name:          &name,
		Phone:         &phone,
		Status:        &status,
		TransportType: &transportType,
	}
	expectedCourier := &entities.Courier{
		ID:            1,
		Name:          *req.Name,
		Phone:         *req.Phone,
		Status:        vo.CourierStatus(*req.Status),
		TransportType: vo.TransportType(*req.TransportType),
		CreatedAt:     &now,
	}

	mockService.
		EXPECT().
		UpdateCourier(gomock.Any(), mappers.ToUpdateCourierInput(req)).
		Return(expectedCourier, nil)

	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPut, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateCourier(w, r)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateCourier_Failure_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	body := []byte("invalid")
	r := httptest.NewRequest(http.MethodPut, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateCourier_Failure_MissingCourierID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	name := "John"
	phone := "+79991234567"
	req := dto.CourierUpdateRequest{
		ID:    0,
		Name:  &name,
		Phone: &phone,
	}
	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPut, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateCourier_Failure_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	name := "J"
	phone := "+79991234567"
	req := dto.CourierUpdateRequest{
		ID:    1,
		Name:  &name,
		Phone: &phone,
	}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		UpdateCourier(gomock.Any(), mappers.ToUpdateCourierInput(req)).
		Return(nil, svcerr.ErrValidation)

	r := httptest.NewRequest(http.MethodPut, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateCourier_Failure_CourierNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	name := "John"
	phone := "+79991234567"
	req := dto.CourierUpdateRequest{
		ID:    999,
		Name:  &name,
		Phone: &phone,
	}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		UpdateCourier(gomock.Any(), mappers.ToUpdateCourierInput(req)).
		Return(nil, svcerr.ErrNotFound)

	r := httptest.NewRequest(http.MethodPut, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateCourier(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateCourier_Failure_PhoneAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockcourierService(ctrl)
	handler := NewCourierHandler(mockService)

	name := "John"
	phone := "+79991234567"
	req := dto.CourierUpdateRequest{
		ID:    1,
		Name:  &name,
		Phone: &phone, // номер уже используется другим курьером
	}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		UpdateCourier(gomock.Any(), mappers.ToUpdateCourierInput(req)).
		Return(nil, svcerr.ErrAlreadyExists)

	r := httptest.NewRequest(http.MethodPut, "/couriers", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateCourier(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}
