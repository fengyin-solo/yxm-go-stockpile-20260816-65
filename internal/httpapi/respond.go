package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/example/stockpile/internal/model"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, mapError(err), apiError{Error: err.Error()})
}

func writeValidationErrors(w http.ResponseWriter, ve any) {
	writeJSON(w, http.StatusBadRequest, ve)
}

func mapError(err error) int {
	switch err {
	case model.ErrNotFound:
		return http.StatusNotFound
	case model.ErrAlreadyExists:
		return http.StatusConflict
	case model.ErrInvalidInput:
		return http.StatusBadRequest
	case model.ErrUnauthorized:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	if maxBytes > 0 {
		r.Body = http.MaxBytesReader(nil, r.Body, maxBytes)
	}
	return json.NewDecoder(r.Body).Decode(dst)
}

type apiError struct {
	Error string `json:"error"`
}
