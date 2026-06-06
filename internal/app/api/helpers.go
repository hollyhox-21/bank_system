package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/hollyhox-21/bank_system/internal/middlewares"
	"github.com/hollyhox-21/bank_system/internal/usecases"
)

func mustUserID(r *http.Request) uuid.UUID {
	userID, _ := middlewares.UserID(r.Context())
	return userID
}

func decode(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return false
	}
	return true
}

func respond(w http.ResponseWriter, data interface{}, err error, okStatus int) {
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, usecases.ErrInvalidInput):
			status = http.StatusBadRequest
		case errors.Is(err, usecases.ErrUnauthorized):
			status = http.StatusUnauthorized
		case errors.Is(err, usecases.ErrForbidden):
			status = http.StatusForbidden
		case errors.Is(err, usecases.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(err, usecases.ErrAlreadyExists):
			status = http.StatusConflict
		case errors.Is(err, usecases.ErrInsufficientFunds):
			status = http.StatusPaymentRequired
		}
		writeJSON(w, status, errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, okStatus, data)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
