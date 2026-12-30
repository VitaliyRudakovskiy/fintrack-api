package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"fintrack-api/internal/goal"
	"fintrack-api/internal/goal/service"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
)

type Handler interface {
	Create(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type GoalHandler struct {
	svc    service.Service
	logger *slog.Logger
}

var _ Handler = (*GoalHandler)(nil)

func NewHandler(svc service.Service, logger *slog.Logger) *GoalHandler {
	return &GoalHandler{svc: svc, logger: logger}
}

func (h *GoalHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, goal.ErrValidation), errors.Is(err, goal.ErrInvalidID):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	case errors.Is(err, goal.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), "not_found")
	case errors.Is(err, goal.ErrArchived), errors.Is(err, goal.ErrInUse):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "conflict")
	default:
		h.logger.Error("goal request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}
