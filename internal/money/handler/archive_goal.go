package handler

import (
	"encoding/json"
	"errors"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"io"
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

	var req money.ArchiveGoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	archived, err := h.svc.ArchiveGoal(r.Context(), goalID, profileID, req.ExpectedCents)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, goal.ToGoalDTO(archived))
}
