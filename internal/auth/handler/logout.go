package handler

import (
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"net/http"
)

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token, ok := middleware.BearerToken(r)
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	if err := h.svc.Logout(r.Context(), token); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusNoContent, nil)
}
