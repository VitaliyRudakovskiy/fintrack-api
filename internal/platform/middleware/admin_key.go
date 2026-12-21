package middleware

import (
	"crypto/subtle"
	"fintrack-api/internal/platform/httpx"
	"net/http"
)

const HeaderAdminKey = "X-Admin-Key"

func AdminKey(adminKey string) func(http.Handler) http.Handler {
	expected := []byte(adminKey)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := []byte(r.Header.Get(HeaderAdminKey))

			equal := subtle.ConstantTimeCompare(got, expected)
			if len(expected) == 0 || len(got) != len(expected) || equal != 1 {
				httpx.WriteError(w, http.StatusForbidden, "forbidden", "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
