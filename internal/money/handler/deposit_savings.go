package handler

import (
	"encoding/json"
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"net/http"
)

func (h *MoneyHandler) DepositSavings(w http.ResponseWriter, r *http.Request) {
	profileID, authenticated := middleware.GetProfileID(r.Context())
	if !authenticated {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req money.DepositSavingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	key := r.Header.Get("Idempotency-Key")

	id, isNew, err := h.svc.DepositSavings(r.Context(), key, money.SavingsDeposit{
		AmountCents: req.AmountCents,
		Note:        req.Note,
		ProfileID:   profileID,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	status := http.StatusOK
	if isNew {
		status = http.StatusCreated
	}

	httpx.WriteJSON(w, status, money.DepositSavingsDTO{
		ID:          id,
		AmountCents: req.AmountCents,
	})
}
