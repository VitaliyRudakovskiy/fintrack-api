package handler

import (
	"errors"
	"log/slog"
	"net/http"

	c "fintrack-api/internal/category"
	"fintrack-api/internal/category/service"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
)

type Handler interface {
	Create(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
	parseID(w http.ResponseWriter, r *http.Request) (int64, bool)
}

type CategoryHandler struct {
	svc    service.Service
	logger *slog.Logger
}

var _ Handler = (*CategoryHandler)(nil)

func NewHandler(svc service.Service, logger *slog.Logger) *CategoryHandler {
	return &CategoryHandler{svc: svc, logger: logger}
}

func (h *CategoryHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, c.ErrValidation), errors.Is(err, c.ErrInvalidId):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	case errors.Is(err, c.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), "not_found")
	case errors.Is(err, c.ErrConflict), errors.Is(err, c.ErrInUse):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "conflict")
	default:
		h.logger.Error("category request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}
