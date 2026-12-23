package handler

import (
	"net/http"
	"strconv"

	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"fintrack-api/internal/profile"
)

func (h *ProfileHandler) GetById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	numID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || numID <= 0 {
		h.logger.Warn("invalid profile id",
			"request_id", middleware.GetRequestID(r.Context()),
			"id", id,
			"error", err,
		)
		httpx.WriteError(w, http.StatusBadRequest, "id must be a positive number", "validation_error")
		return
	}

	found, err := h.svc.GetByID(r.Context(), numID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, profile.ToProfileDTO(found))
}
