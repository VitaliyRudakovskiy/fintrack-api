package handler

import (
	"fintrack-api/internal/goal"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *GoalHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	goals := make([]goal.GoalDTO, 0, len(list))
	for _, g := range list {
		goals = append(goals, goal.ToGoalDTO(g))
	}

	httpx.WriteJSON(w, http.StatusOK, goals)
}
