package health

import "net/http"

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// Check отвечает только на вопрос «жив ли сервер».
// Базу не трогает: частые проверки не давали бы Neon засыпать.
func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("status ok"))
}
