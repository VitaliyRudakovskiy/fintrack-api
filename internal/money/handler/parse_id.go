package handler

import (
	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	"net/http"
	"strconv"
)

func (h *MoneyHandler) parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id := r.PathValue("id")

	numID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || numID <= 0 {
		h.logger.Warn("invalid savings operation id",
			"request_id", middleware.GetRequestID(r.Context()),
			"id", id,
			"error", err,
		)
		httpx.WriteError(w, http.StatusBadRequest, "id must be a positive number", "validation_error")
		return 0, false
	}

	return numID, true
}
