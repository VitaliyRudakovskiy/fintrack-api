package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"fintrack-api/internal/report"
	"fintrack-api/internal/report/service"
)

type Handler interface {
	Summary(w http.ResponseWriter, r *http.Request)
}

type ReportHandler struct {
	svc    service.Service
	logger *slog.Logger
}

var _ Handler = (*ReportHandler)(nil)

func NewHandler(svc service.Service, logger *slog.Logger) *ReportHandler {
	return &ReportHandler{svc: svc, logger: logger}
}

func (h *ReportHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, report.ErrValidation):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	default:
		h.logger.Error("report request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}
