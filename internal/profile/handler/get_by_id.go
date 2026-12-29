package handler

import (
	"net/http"

	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/profile"
)

func (h *ProfileHandler) GetById(w http.ResponseWriter, r *http.Request) {
	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	found, err := h.svc.GetByID(r.Context(), numID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, profile.ToProfileDTO(found))
}
