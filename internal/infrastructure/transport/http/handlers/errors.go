package handlers

import (
	"errors"
	"net/http"

	svcerr "service-courier/internal/services/errors"
	pkg "service-courier/pkg/http"
)

func HandleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, svcerr.ErrNotFound):
		pkg.RespondError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, svcerr.ErrAlreadyExists), errors.Is(err, svcerr.ErrNoAvailableCouriers):
		pkg.RespondError(w, http.StatusConflict, err.Error())
	case errors.Is(err, svcerr.ErrValidation), errors.Is(err, svcerr.ErrInvalidInput):
		pkg.RespondError(w, http.StatusBadRequest, err.Error())
	default:
		pkg.RespondError(w, http.StatusInternalServerError, "Internal server error")
	}
}
