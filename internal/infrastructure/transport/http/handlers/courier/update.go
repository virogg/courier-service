package courier

import (
	"encoding/json"
	"net/http"

	"service-courier/internal/infrastructure/transport/dto"
	"service-courier/internal/infrastructure/transport/http/handlers"
	"service-courier/internal/infrastructure/transport/mappers"
	pkg "service-courier/pkg/http"
)

func (h *CourierHandler) UpdateCourier(w http.ResponseWriter, r *http.Request) {
	var req dto.CourierUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		pkg.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ID == 0 {
		pkg.RespondError(w, http.StatusBadRequest, "Courier ID is required")
		return
	}

	input := mappers.ToUpdateCourierInput(req)
	courier, err := h.service.UpdateCourier(r.Context(), input)
	if err != nil {
		handlers.HandleServiceError(w, err)
		return
	}

	pkg.RespondJSON(w, http.StatusOK, mappers.CourierToResponse(courier))
}
