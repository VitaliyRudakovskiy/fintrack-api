package handler

import (
	"fintrack-api/internal/money"
	"fintrack-api/internal/platform/httpx"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

func (h *MoneyHandler) ListSavingsDeposits(w http.ResponseWriter, r *http.Request) {
	page, err := parsePage(r.URL.Query())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	deposits, err := h.svc.ListSavingsDeposits(r.Context(), page)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toDepositDTOs(deposits))
}

func (h *MoneyHandler) ListGoalDeposits(w http.ResponseWriter, r *http.Request) {
	goalID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	page, err := parsePage(r.URL.Query())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	deposits, err := h.svc.ListGoalDeposits(r.Context(), goalID, page)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toDepositDTOs(deposits))
}

func parsePage(query url.Values) (money.Page, error) {
	var page money.Page

	if value := query.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil {
			return money.Page{}, fmt.Errorf("limit must be a valid int: %w", money.ErrValidation)
		}
		page.Limit = limit
	}

	if value := query.Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil {
			return money.Page{}, fmt.Errorf("offset must be a valid int: %w", money.ErrValidation)
		}
		page.Offset = offset
	}

	return page, nil
}

func toDepositDTOs(deposits []money.Deposit) []money.DepositDTO {
	list := make([]money.DepositDTO, 0, len(deposits))
	for _, d := range deposits {
		list = append(list, money.DepositDTO{
			ID:          d.ID,
			AmountCents: d.AmountCents,
			Note:        d.Note,
			AuthorID:    d.AuthorID,
			CreatedAt:   d.CreatedAt.UTC(),
		})
	}

	return list
}
