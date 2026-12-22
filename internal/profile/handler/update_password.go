package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	p "fintrack-api/internal/profile"
)

func (h *ProfileHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.logger.Warn("invalid profile id",
			"request_id", middleware.GetRequestID(r.Context()),
			"id", r.PathValue("id"),
			"error", err,
		)
		httpx.WriteError(w, http.StatusBadRequest, "id must be a positive number", "validation_error")
		return
	}

	var req p.UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	if _, err := h.svc.ResetPassword(r.Context(), id, req.NewPassword); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusNoContent, nil)
}
