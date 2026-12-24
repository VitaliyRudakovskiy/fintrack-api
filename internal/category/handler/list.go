package handler

import (
	"fintrack-api/internal/category"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.svc.List(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	items := make([]category.CategoryDTO, 0, len(categories))
	for _, c := range categories {
		items = append(items, category.ToCategoryDTO(c))
	}

	httpx.WriteJSON(w, http.StatusOK, items)
}
