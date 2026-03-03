package domain

import (
	"errors"
	"fmt"
	"net/http"
)

// ──────────────────────────────────────────────────────────
// Domain Errors
// ──────────────────────────────────────────────────────────

// AppError is a structured error that maps to an HTTP status code.
type AppError struct {
	Code    int    `json:"-"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Common domain errors.
var (
	ErrNotFound = &AppError{
		Code:    http.StatusNotFound,
		Type:    "NOT_FOUND",
		Message: "resource not found",
	}

	ErrConflict = &AppError{
		Code:    http.StatusConflict,
		Type:    "CONFLICT",
		Message: "resource already exists",
	}

	ErrIdempotencyConflict = &AppError{
		Code:    http.StatusUnprocessableEntity,
		Type:    "IDEMPOTENCY_CONFLICT",
		Message: "idempotency key already used with different request body",
	}

	ErrInvalidInput = &AppError{
		Code:    http.StatusBadRequest,
		Type:    "INVALID_INPUT",
		Message: "invalid request input",
	}

	ErrNoAddressAvailable = &AppError{
		Code:    http.StatusServiceUnavailable,
		Type:    "NO_ADDRESS_AVAILABLE",
		Message: "no deposit address available in pool for this network",
	}

	ErrInvalidTransition = &AppError{
		Code:    http.StatusConflict,
		Type:    "INVALID_TRANSITION",
		Message: "invalid charge status transition",
	}

	ErrUnauthorized = &AppError{
		Code:    http.StatusUnauthorized,
		Type:    "UNAUTHORIZED",
		Message: "invalid or missing API key",
	}

	ErrRateLimited = &AppError{
		Code:    http.StatusTooManyRequests,
		Type:    "RATE_LIMITED",
		Message: "too many requests",
	}
)

// NewValidationError creates a validation error with a message.
func NewValidationError(msg string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Type:    "VALIDATION_ERROR",
		Message: msg,
	}
}

// IsAppError checks if an error is an AppError and extracts it.
func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
