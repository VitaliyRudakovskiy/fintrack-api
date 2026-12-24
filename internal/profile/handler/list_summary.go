package handler

import (
	"fintrack-api/internal/platform/httpx"
	p "fintrack-api/internal/profile"
	"net/http"
)

func (h *ProfileHandler) ListSummary(w http.ResponseWriter, r *http.Request) {
	profiles, err := h.svc.ListSummary(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	items := make([]p.ProfileSummaryDTO, 0, len(profiles))
	for _, item := range profiles {
		items = append(items, p.ProfileSummaryDTO{
			ID:    item.ID,
			Name:  item.Name,
			Color: item.Color,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, items)
}
