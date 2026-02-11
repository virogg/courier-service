package delivery

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"service-courier/internal/domain/entities"
	"service-courier/internal/domain/valueobjects"
	"service-courier/internal/infrastructure/transport/dto"
	"service-courier/internal/infrastructure/transport/http/handlers/delivery/mocks"
	"service-courier/internal/infrastructure/transport/mappers"
	svcerr "service-courier/internal/services/errors"
)

func TestAssignCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	now := time.Now().UTC()
	req := dto.DeliveryAssignRequest{OrderID: "ORDER-123"}
	courier := &entities.Courier{
		ID:            1,
		Name:          "John",
		Phone:         "+79991234567",
		Status:        valueobjects.CourierStatusBusy,
		TransportType: valueobjects.TransportOnFoot,
		CreatedAt:     &now,
	}
	delivery := &entities.Delivery{
		ID:         1,
		Status:     valueobjects.DeliveryStatusAssigned,
		CourierID:  1,
		OrderID:    req.OrderID,
		AssignedAt: now,
		Deadline:   now.Add(30 * time.Minute),
	}

	mockService.
		EXPECT().
		AssignCourier(gomock.Any(), mappers.ToAssignDeliveryInput(req)).
		Return(courier, delivery, nil)

	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.AssignCourier(w, r)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestAssignCourier_Failure_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	body := []byte("invalid")
	r := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.AssignCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAssignCourier_Failure_NoAvailableCouriers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	req := dto.DeliveryAssignRequest{OrderID: "ORDER-123"}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		AssignCourier(gomock.Any(), mappers.ToAssignDeliveryInput(req)).
		Return(nil, nil, svcerr.ErrNoAvailableCouriers)

	r := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.AssignCourier(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestAssignCourier_Failure_EmptyOrderID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	req := dto.DeliveryAssignRequest{OrderID: ""}
	body, _ := json.Marshal(req)

	r := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.AssignCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	require.Contains(t, response["error"], "order_id is required")
}

func TestAssignCourier_Failure_DeliveryAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	req := dto.DeliveryAssignRequest{OrderID: "ORDER-123"}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		AssignCourier(gomock.Any(), mappers.ToAssignDeliveryInput(req)).
		Return(nil, nil, svcerr.ErrAlreadyExists)

	r := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.AssignCourier(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestUnassignCourier_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	now := time.Now().UTC()
	req := dto.DeliveryUnassignRequest{OrderID: "ORDER-123"}
	delivery := &entities.Delivery{
		ID:         1,
		Status:     valueobjects.DeliveryStatusUnassigned,
		CourierID:  1,
		OrderID:    req.OrderID,
		AssignedAt: now,
		Deadline:   now.Add(30 * time.Minute),
	}

	mockService.
		EXPECT().
		UnassignCourier(gomock.Any(), mappers.ToUnassignDeliveryInput(req)).
		Return(delivery, nil)

	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UnassignCourier(w, r)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestUnassignCourier_Failure_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	body := []byte("invalid")
	r := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UnassignCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUnassignCourier_Failure_DeliveryNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	req := dto.DeliveryUnassignRequest{OrderID: "ORDER-999"}
	body, _ := json.Marshal(req)

	mockService.
		EXPECT().
		UnassignCourier(gomock.Any(), mappers.ToUnassignDeliveryInput(req)).
		Return(nil, svcerr.ErrNotFound)

	r := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UnassignCourier(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestUnassignCourier_Failure_EmptyOrderID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockdeliveryService(ctrl)
	handler := &DeliveryHandler{deliveryService: mockService}

	req := dto.DeliveryUnassignRequest{OrderID: ""}
	body, _ := json.Marshal(req)

	r := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UnassignCourier(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	require.Contains(t, response["error"], "order_id is required")
}
