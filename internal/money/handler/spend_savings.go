package handler

import (
	"encoding/json"
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"fintrack-api/internal/transaction"
	"net/http"
	"time"
)

func (h *MoneyHandler) SpendSavings(w http.ResponseWriter, r *http.Request) {
	authorID, authenticated := middleware.GetProfileID(r.Context())
	if !authenticated {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req money.SpendSavingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	date, err := time.Parse(time.DateOnly, req.Date)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "date must be in format YYYY-MM-DD", "validation_error")
		return
	}

	transactionRequest := transaction.CreateTransaction{
		AmountCents: req.AmountCents,
		CategoryID:  req.CategoryID,
		Date:        date,
		Note:        req.Note,
		AuthorID:    authorID,
	}

	key := r.Header.Get("Idempotency-Key")

	res, isNew, err := h.transactions.SpendSavings(r.Context(), key, transactionRequest)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	status := http.StatusOK
	if isNew {
		status = http.StatusCreated
	}

	httpx.WriteJSON(w, status, transaction.ToTransactionDTO(res))
}
