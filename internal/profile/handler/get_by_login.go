package handler

import (
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/profile"
	"net/http"
)

func (h *ProfileHandler) GetByLogin(w http.ResponseWriter, r *http.Request) {
	login := r.PathValue("login")

	found, err := h.svc.GetByLogin(r.Context(), login)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, profile.ToProfileDTO(found))
}
