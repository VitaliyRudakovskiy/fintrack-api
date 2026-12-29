package handler

import (
	"encoding/json"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *GoalHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req goal.GoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	created, err := h.svc.Create(r.Context(), goal.CreateGoal{
		Name:        req.Name,
		TargetCents: req.TargetCents,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, goal.ToGoalDTO(created))
}
