package router

import (
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

type errorWriter struct {
	http.ResponseWriter
	replaced bool
}

func (w *errorWriter) WriteHeader(code int) {
	switch code {
	case http.StatusNotFound:
		w.replaced = true
		httpx.WriteError(w.ResponseWriter, code, "route not found", "not_found")
	case http.StatusMethodNotAllowed:
		w.replaced = true
		httpx.WriteError(w.ResponseWriter, code, "method not allowed", "method_not_allowed")
	default:
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *errorWriter) Write(p []byte) (int, error) {
	if w.replaced {
		return len(p), nil
	}
	return w.ResponseWriter.Write(p)
}

func jsonErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			w = &errorWriter{ResponseWriter: w}
		}
		mux.ServeHTTP(w, r)
	})
}
