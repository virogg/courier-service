package delivery

import (
	"encoding/json"
	"net/http"

	"service-courier/internal/infrastructure/transport/dto"
	"service-courier/internal/infrastructure/transport/http/handlers"
	"service-courier/internal/infrastructure/transport/mappers"
	pkg "service-courier/pkg/http"
)

func (h *DeliveryHandler) AssignCourier(w http.ResponseWriter, r *http.Request) {
	var req dto.DeliveryAssignRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		pkg.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.OrderID == "" {
		pkg.RespondError(w, http.StatusBadRequest, "order_id is required")
		return
	}

	input := mappers.ToAssignDeliveryInput(req)
	courier, delivery, err := h.deliveryService.AssignCourier(r.Context(), input)
	if err != nil {
		handlers.HandleServiceError(w, err)
		return
	}

	pkg.RespondJSON(w, http.StatusOK, mappers.ToAssignResponse(courier, delivery))
}
