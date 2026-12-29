package handler

import (
	"encoding/json"
	"fintrack-api/internal/category"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	var req category.CreateCategory
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}

	updated, err := h.svc.Update(r.Context(), numID, req)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, category.ToCategoryDTO(updated))
}
