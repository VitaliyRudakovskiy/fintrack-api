package handler

import (
	"encoding/json"
	"net/http"

	"fintrack-api/internal/platform/httpx"
	p "fintrack-api/internal/profile"
)

func (h *ProfileHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	var req p.UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	if _, err := h.svc.ResetPassword(r.Context(), numID, req.NewPassword); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusNoContent, nil)
}
