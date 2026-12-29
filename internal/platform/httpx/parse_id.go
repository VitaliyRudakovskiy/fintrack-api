package httpx

import (
	"net/http"
	"strconv"
)

func ParseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		WriteError(w, http.StatusBadRequest, "id must be a positive number", "validation_error")
		return 0, false
	}

	return id, true
}
