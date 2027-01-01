package errors

import "net/http"

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *AppError) Error() string { return e.Message }

func New(code, msg string, status int) *AppError {
	return &AppError{Code: code, Message: msg, Status: status}
}

var (
	ErrUnauthorized = New("unauthorized", "unauthorized", http.StatusUnauthorized)
	ErrForbidden    = New("forbidden", "forbidden", http.StatusForbidden)
	ErrNotFound     = New("not_found", "not found", http.StatusNotFound)
	ErrConflict     = New("conflict", "conflict", http.StatusConflict)
	ErrInternal     = New("internal", "internal error", http.StatusInternalServerError)
	ErrValidation   = New("validation_error", "validation failed", http.StatusBadRequest)
	ErrRateLimited  = New("rate_limited", "too many requests", http.StatusTooManyRequests)
)