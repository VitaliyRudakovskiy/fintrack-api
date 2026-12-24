package router

import (
	authhandler "fintrack-api/internal/auth/handler"
	"fintrack-api/internal/health"
	"fintrack-api/internal/platform/middleware"
	profilehandler "fintrack-api/internal/profile/handler"
	"log/slog"
	"net/http"
)

type Deps struct {
	AdminKey      string
	Auth          *authhandler.AuthHandler
	Authenticator middleware.Authenticator
	Health        *health.Handler
	Logger        *slog.Logger
	Profiles      *profilehandler.ProfileHandler
}

func New(deps Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", deps.Health.Check)

	admin := middleware.AdminKey(deps.AdminKey)
	mux.Handle("POST /api/v1/admin/profiles", admin(http.HandlerFunc(deps.Profiles.Create)))
	mux.Handle("GET /api/v1/admin/profiles", admin(http.HandlerFunc(deps.Profiles.List)))
	mux.Handle("GET /api/v1/admin/profiles/{id}", admin(http.HandlerFunc(deps.Profiles.GetById)))
	mux.Handle("GET /api/v1/admin/profiles/login/{login}", admin(http.HandlerFunc(deps.Profiles.GetByLogin)))
	mux.Handle("POST /api/v1/admin/profiles/{id}/reset-password", admin(http.HandlerFunc(deps.Profiles.UpdatePassword)))

	authed := middleware.Auth(deps.Authenticator, deps.Logger)
	mux.Handle("GET /api/v1/profiles", authed(http.HandlerFunc(deps.Profiles.ListSummary)))
	mux.HandleFunc("POST /api/v1/auth/login", deps.Auth.Login)
	mux.Handle("POST /api/v1/auth/logout", authed(http.HandlerFunc(deps.Auth.Logout)))
	mux.Handle("GET /api/v1/auth/me", authed(http.HandlerFunc(deps.Auth.Me)))

	return mux
}
