package handler

import (
	"encoding/json"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *GoalHandler) Update(w http.ResponseWriter, r *http.Request) {
	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	var req goal.GoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	created, err := h.svc.Update(r.Context(), numID, goal.CreateGoal{
		Name:        req.Name,
		TargetCents: req.TargetCents,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, goal.ToGoalDTO(created))
}
