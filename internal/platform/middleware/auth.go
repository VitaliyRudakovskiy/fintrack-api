package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"fintrack-api/internal/auth"
	"fintrack-api/internal/platform/httpx"
)

const (
	profileIDKey        contextKey = "profile_id"
	HeaderAuthorization string     = "Authorization"
)

type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (int64, error)
}

func Auth(authenticator Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := BearerToken(r)
			if !ok {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}

			profileID, err := authenticator.Authenticate(r.Context(), token)
			if errors.Is(err, auth.ErrUnauthorized) {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}
			if err != nil {
				logger.Error("authenticate request",
					"request_id", GetRequestID(r.Context()),
					"error", err,
				)
				httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
				return
			}

			ctx := context.WithValue(r.Context(), profileIDKey, profileID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func BearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get(HeaderAuthorization), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)
	return token, token != ""
}

func GetProfileID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(profileIDKey).(int64)
	return id, ok
}
