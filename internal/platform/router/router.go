package router

import (
	"fintrack-api/internal/health"
	"fintrack-api/internal/platform/middleware"
	profilehandler "fintrack-api/internal/profile/handler"
	"net/http"
)

type Deps struct {
	AdminKey string
	Health   *health.Handler
	Profiles *profilehandler.ProfileHandler
}

func New(deps Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", deps.Health.Check)

	admin := middleware.AdminKey(deps.AdminKey)
	mux.Handle("POST /api/v1/admin/profiles", admin(http.HandlerFunc(deps.Profiles.Create)))
	mux.Handle("GET /api/v1/admin/profiles", admin(http.HandlerFunc(deps.Profiles.List)))
	mux.Handle("GET /api/v1/admin/profiles/{id}", admin(http.HandlerFunc(deps.Profiles.GetById)))
	mux.Handle("GET /api/v1/admin/profiles/login/{login}", admin(http.HandlerFunc(deps.Profiles.GetByLogin)))
	mux.Handle("PATCH /api/v1/admin/profiles/{id}/reset-password", admin(http.HandlerFunc(deps.Profiles.UpdatePassword)))

	return mux
}
