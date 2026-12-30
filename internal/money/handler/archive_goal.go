package handler

import (
	"fintrack-api/internal/goal"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"net/http"
)

func (h *MoneyHandler) ArchiveGoal(w http.ResponseWriter, r *http.Request) {
	profileID, authenticated := middleware.GetProfileID(r.Context())
	if !authenticated {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	goalID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	archived, err := h.svc.ArchiveGoal(r.Context(), goalID, profileID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, goal.ToGoalDTO(archived))
}
