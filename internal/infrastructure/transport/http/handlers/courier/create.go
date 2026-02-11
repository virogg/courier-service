package courier

import (
	"encoding/json"
	"net/http"

	"service-courier/internal/infrastructure/transport/dto"
	"service-courier/internal/infrastructure/transport/http/handlers"
	"service-courier/internal/infrastructure/transport/mappers"
	pkg "service-courier/pkg/http"
)

func (h *CourierHandler) CreateCourier(w http.ResponseWriter, r *http.Request) {
	var req dto.CourierCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		pkg.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" {
		pkg.RespondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Phone == "" {
		pkg.RespondError(w, http.StatusBadRequest, "phone is required")
		return
	}

	input := mappers.ToCreateCourierInput(req)
	courier, err := h.service.CreateCourier(r.Context(), input)
	if err != nil {
		handlers.HandleServiceError(w, err)
		return
	}

	pkg.RespondJSON(w, http.StatusCreated, mappers.CourierToResponse(courier))
}
