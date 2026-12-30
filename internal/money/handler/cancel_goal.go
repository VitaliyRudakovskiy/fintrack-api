package handler

import (
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"net/http"
)

func (h *MoneyHandler) CancelGoalDeposit(w http.ResponseWriter, r *http.Request) {
	profileID, authenticated := middleware.GetProfileID(r.Context())
	if !authenticated {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	err := h.svc.CancelGoalDeposit(r.Context(), numID, profileID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusNoContent, nil)
}
