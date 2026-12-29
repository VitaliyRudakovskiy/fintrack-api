package handler

import (
	"fintrack-api/internal/goal"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *GoalHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	found, err := h.svc.GetByID(r.Context(), numID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, goal.ToGoalDTO(found))
}
