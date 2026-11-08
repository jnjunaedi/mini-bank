package utils

import (
	"errors"
	"mini-bank/pkg/utils/apperror"
	"net/http"
)

func ErrorMapper(w http.ResponseWriter, err error) {
	var errorStr string
	var httpStatus int

	switch {
	case errors.Is(err, apperror.ErrBadRequest):
		errorStr = err.Error()
		httpStatus = http.StatusBadRequest
	case errors.Is(err, apperror.ErrConflict):
		errorStr = err.Error()
		httpStatus = http.StatusConflict
	case errors.Is(err, apperror.ErrNotFound):
		errorStr = err.Error()
		httpStatus = http.StatusNotFound
	case errors.Is(err, apperror.ErrUnauthorized):
		errorStr = err.Error()
		httpStatus = http.StatusUnauthorized
	case errors.Is(err, apperror.ErrForbidden):
		errorStr = err.Error()
		httpStatus = http.StatusForbidden
	case errors.Is(err, apperror.ErrInternalServer):
		errorStr = err.Error()
		httpStatus = http.StatusInternalServerError
	default:
		errorStr = "error internal server"
		httpStatus = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	WriteJSON(w, httpStatus, map[string]string{"error": errorStr})
}
