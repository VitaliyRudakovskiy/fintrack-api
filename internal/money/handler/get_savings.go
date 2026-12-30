package handler

import (
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *MoneyHandler) GetSavings(w http.ResponseWriter, r *http.Request) {
	savings, err := h.svc.GetSavings(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, money.SavingsDTO{
		BalanceCents: savings.BalanceCents,
		UpdatedAt:    savings.UpdatedAt.UTC(),
	})
}
