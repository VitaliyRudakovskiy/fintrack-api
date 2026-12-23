package handler

import (
	"encoding/json"
	"fintrack-api/internal/platform/httpx"
	p "fintrack-api/internal/profile"
	"net/http"
)

func (h *ProfileHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req p.CreateProfileInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	created, err := h.svc.Create(r.Context(), p.CreateProfileInput{
		Name:        req.Name,
		Login:       req.Login,
		Color:       req.Color,
		Password:    req.Password,
		SalaryDates: req.SalaryDates,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, p.ToProfileDTO(created))
}
