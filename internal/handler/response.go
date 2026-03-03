package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Sukooos/walletpay/internal/domain"
)

// ──────────────────────────────────────────────────────────
// Response helpers
// ──────────────────────────────────────────────────────────

// Envelope is the standard API response wrapper.
type Envelope struct {
	Data  interface{} `json:"data,omitempty"`
	Error *ErrorBody  `json:"error,omitempty"`
	Meta  *Meta       `json:"meta,omitempty"`
}

// ErrorBody is the error object in the envelope.
type ErrorBody struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// Meta holds pagination metadata.
type Meta struct {
	Page  int `json:"page,omitempty"`
	Limit int `json:"limit,omitempty"`
	Total int `json:"total,omitempty"`
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data) //nolint:errcheck
}

// writeSuccess writes a success response.
func writeSuccess(w http.ResponseWriter, status int, data interface{}) {
	writeJSON(w, status, Envelope{Data: data})
}

// writeError writes an error response. Handles domain.AppError.
func writeError(w http.ResponseWriter, err error) {
	if appErr, ok := domain.IsAppError(err); ok {
		writeJSON(w, appErr.Code, Envelope{
			Error: &ErrorBody{
				Type:    appErr.Type,
				Message: appErr.Message,
			},
		})
		return
	}
	writeJSON(w, http.StatusInternalServerError, Envelope{
		Error: &ErrorBody{
			Type:    "INTERNAL_ERROR",
			Message: "an unexpected error occurred",
		},
	})
}
