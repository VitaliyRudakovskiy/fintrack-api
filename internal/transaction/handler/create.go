package handler

import (
	"encoding/json"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"fintrack-api/internal/transaction"
	"net/http"
	"time"
)

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	authorID, authenticated := middleware.GetProfileID(r.Context())
	if !authenticated {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req transaction.CreateTransactionRequest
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
		Type:        req.Type,
		CategoryID:  req.CategoryID,
		Date:        date,
		Note:        req.Note,
		AuthorID:    authorID,
	}

	key := r.Header.Get("Idempotency-Key")

	res, isNew, err := h.svc.Create(r.Context(), key, transactionRequest)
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
