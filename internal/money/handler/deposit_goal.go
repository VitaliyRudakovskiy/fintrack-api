package handler

import (
	"encoding/json"
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"net/http"
)

func (h *MoneyHandler) DepositGoal(w http.ResponseWriter, r *http.Request) {
	profileID, authenticated := middleware.GetProfileID(r.Context())
	if !authenticated {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	goalID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	var req money.DepositGoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	key := r.Header.Get("Idempotency-Key")

	id, isNew, err := h.svc.DepositGoal(r.Context(), key, money.GoalDeposit{
		GoalID:      goalID,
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

	httpx.WriteJSON(w, status, money.DepositGoalDTO{
		ID:          id,
		GoalID:      goalID,
		AmountCents: req.AmountCents,
	})
}
