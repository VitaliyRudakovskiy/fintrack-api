package handler

import (
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	numID, ok := httpx.ParseID(w, r)
	if !ok {
		return
	}

	err := h.svc.Delete(r.Context(), numID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusNoContent, nil)
}
