package api

import (
	"net/http"

	"github.com/lib/pq"
)

func MapPostgresError(err error) (int, string) {
	pqErr, ok := err.(*pq.Error)
	if !ok {
		return http.StatusInternalServerError, "internal server error"
	}

	switch pqErr.Code {
	case "23505":
		return http.StatusConflict, "resource already exists"
	case "23503":
		return http.StatusBadRequest, "invalid reference"
	case "23502":
		return http.StatusBadRequest, "missing required field"
	case "23514":
		return http.StatusBadRequest, "invalid value"
	case "22P02":
		return http.StatusBadRequest, "invalid input format"
	case "40P01", "40001":
		return http.StatusConflict, "request conflict, please retry"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
