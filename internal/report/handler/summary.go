package handler

import (
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/report"
	"net/http"
	"time"
)

func (h *ReportHandler) Summary(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	from, err := time.Parse(time.DateOnly, query.Get("from"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "from must be in format YYYY-MM-DD", "validation_error")
		return
	}

	to, err := time.Parse(time.DateOnly, query.Get("to"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "to must be in format YYYY-MM-DD", "validation_error")
		return
	}

	summary, err := h.svc.Summary(r.Context(), from, to)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, report.ToSummaryDTO(summary))
}
