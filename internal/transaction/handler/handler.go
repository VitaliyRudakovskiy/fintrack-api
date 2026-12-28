package handler

import (
	"errors"
	c "fintrack-api/internal/category"
	i "fintrack-api/internal/idempotency"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	t "fintrack-api/internal/transaction"
	transactionsvc "fintrack-api/internal/transaction/service"
	"log/slog"
	"net/http"
)

type Handler interface {
	Create(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type TransactionHandler struct {
	svc    transactionsvc.Service
	logger *slog.Logger
}

func NewHandler(svc transactionsvc.Service, logger *slog.Logger) *TransactionHandler {
	return &TransactionHandler{svc: svc, logger: logger}
}

var _ Handler = (*TransactionHandler)(nil)

func (h *TransactionHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, t.ErrValidation), errors.Is(err, t.ErrInvalidId):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	case errors.Is(err, t.ErrNotFound), errors.Is(err, c.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), "not_found")
	case errors.Is(err, i.ErrConflict):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "idempotency_conflict")
	case errors.Is(err, t.ErrNotCancellable):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "conflict")
	default:
		h.logger.Error("transaction request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}
