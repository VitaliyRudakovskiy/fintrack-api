package handler

import (
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/transaction"
	"net/http"
)

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	filters, err := parseFilter(r.URL.Query())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	transactions, err := h.svc.List(r.Context(), filters)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	transactionsList := make([]transaction.TransactionDTO, 0, len(transactions))
	for _, tr := range transactions {
		transactionsList = append(transactionsList, transaction.ToTransactionDTO(tr))
	}

	httpx.WriteJSON(w, http.StatusOK, transactionsList)
}
