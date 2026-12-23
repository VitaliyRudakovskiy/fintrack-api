package handler

import (
	"errors"
	"fintrack-api/internal/auth"
	"fintrack-api/internal/auth/service"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"log/slog"
	"net/http"
)

type Handler interface {
	Login(w http.ResponseWriter, r *http.Request)
	Logout(w http.ResponseWriter, r *http.Request)
	Me(w http.ResponseWriter, r *http.Request)
}

type AuthHandler struct {
	svc    service.Service
	logger *slog.Logger
}

var _ Handler = (*AuthHandler)(nil)

func NewHandler(svc service.Service, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, logger: logger}
}

func (h *AuthHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrCredentialsRequired):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	case errors.Is(err, auth.ErrInvalidCredentials):
		httpx.WriteError(w, http.StatusUnauthorized, err.Error(), "unauthorized")
	default:
		h.logger.Error("auth request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}
