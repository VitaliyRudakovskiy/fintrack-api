package handler

import (
	"fintrack-api/internal/platform/httpx"
	p "fintrack-api/internal/profile"
	"net/http"
)

func (h *ProfileHandler) List(w http.ResponseWriter, r *http.Request) {
	profiles, err := h.svc.List(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	items := make([]p.ProfileDTO, 0, len(profiles))
	for _, item := range profiles {
		items = append(items, p.ProfileDTO{
			ID:           item.ID,
			Name:         item.Name,
			Login:        item.Login,
			PasswordHash: item.PasswordHash,
			Color:        item.Color,
			BalanceCents: item.BalanceCents,
			SalaryDates:  item.SalaryDates,
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, items)
}
