package handler

import (
	"errors"
	"fintrack-api/internal/category"
	"fintrack-api/internal/idempotency"
	"fintrack-api/internal/money"
	moneysvc "fintrack-api/internal/money/service"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"fintrack-api/internal/transaction"
	transactionsvc "fintrack-api/internal/transaction/service"
	"log/slog"
	"net/http"
)

type Handler interface {
	GetSavings(w http.ResponseWriter, r *http.Request)
	DepositSavings(w http.ResponseWriter, r *http.Request)
	SpendSavings(w http.ResponseWriter, r *http.Request)
}

type MoneyHandler struct {
	svc          moneysvc.Service
	transactions transactionsvc.Service
	logger       *slog.Logger
}

func NewHandler(svc moneysvc.Service, transactions transactionsvc.Service, logger *slog.Logger) *MoneyHandler {
	return &MoneyHandler{svc: svc, transactions: transactions, logger: logger}
}

var _ Handler = (*MoneyHandler)(nil)

func (h *MoneyHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, money.ErrValidation), errors.Is(err, transaction.ErrValidation):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	case errors.Is(err, category.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), "not_found")
	case errors.Is(err, idempotency.ErrConflict):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "idempotency_conflict")
	case errors.Is(err, money.ErrInsufficientFunds):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "insufficient_funds")
	default:
		h.logger.Error("money request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}
