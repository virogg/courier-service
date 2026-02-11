package courier

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"service-courier/internal/infrastructure/transport/dto"
	"service-courier/internal/infrastructure/transport/http/handlers"
	"service-courier/internal/infrastructure/transport/mappers"
	pkg "service-courier/pkg/http"
)

func (h *CourierHandler) GetCourier(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		pkg.RespondError(w, http.StatusBadRequest, "Invalid courier ID")
		return
	}

	courier, err := h.service.GetCourier(r.Context(), id)
	if err != nil {
		handlers.HandleServiceError(w, err)
		return
	}

	pkg.RespondJSON(w, http.StatusOK, mappers.CourierToResponse(courier))
}

func (h *CourierHandler) GetAllCouriers(w http.ResponseWriter, r *http.Request) {
	couriers, err := h.service.GetAll(r.Context())
	if err != nil {
		handlers.HandleServiceError(w, err)
		return
	}

	response := make([]dto.CourierResponse, 0, len(couriers))
	for _, courier := range couriers {
		response = append(response, mappers.CourierToResponse(courier))
	}

	pkg.RespondJSON(w, http.StatusOK, response)
}
