package handler

import (
	"encoding/json"
	"fintrack-api/internal/auth"
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/profile"
	"net/http"
)

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req auth.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	result, err := h.svc.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, auth.LoginResponse{
		Token:   result.Token,
		Profile: profile.ToProfileDTO(result.Profile),
	})
}
