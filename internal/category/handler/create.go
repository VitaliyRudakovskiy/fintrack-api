package handler

import (
	"encoding/json"
	"fintrack-api/internal/category"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req category.CreateCategory
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	created, err := h.svc.Create(r.Context(), req)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, category.ToCategoryDTO(created))
}
