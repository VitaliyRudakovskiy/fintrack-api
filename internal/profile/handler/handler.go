package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"fintrack-api/internal/platform/httpx"
	"fintrack-api/internal/platform/middleware"
	p "fintrack-api/internal/profile"
	"fintrack-api/internal/profile/service"
)

type Handler interface {
	Create(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	GetById(w http.ResponseWriter, r *http.Request)
	GetByLogin(w http.ResponseWriter, r *http.Request)
	UpdatePassword(w http.ResponseWriter, r *http.Request)
}

type TokenRevoker interface {
	DeleteByProfileID(ctx context.Context, profileID int64) error
}

type ProfileHandler struct {
	svc    service.Service
	logger *slog.Logger
}

var _ Handler = (*ProfileHandler)(nil)

func NewHandler(svc service.Service, logger *slog.Logger) *ProfileHandler {
	return &ProfileHandler{svc: svc, logger: logger}
}

func (h *ProfileHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, p.ErrValidation), errors.Is(err, p.ErrInvalidId), errors.Is(err, p.ErrInvalidLogin):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), "validation_error")
	case errors.Is(err, p.ErrConflict), errors.Is(err, p.ErrMaxProfiles):
		httpx.WriteError(w, http.StatusConflict, err.Error(), "conflict")
	case errors.Is(err, p.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), "not_found")
	default:
		h.logger.Error("profile request failed",
			"request_id", middleware.GetRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error", "internal_error")
	}
}

func toDTO(profile p.Profile) p.ProfileDTO {
	salaryDates := profile.SalaryDates
	if salaryDates == nil {
		salaryDates = []int{}
	}

	return p.ProfileDTO{
		ID:           profile.ID,
		Name:         profile.Name,
		Login:        profile.Login,
		Color:        profile.Color,
		BalanceCents: profile.BalanceCents,
		SalaryDates:  salaryDates,
		CreatedAt:    profile.CreatedAt,
		UpdatedAt:    profile.UpdatedAt,
	}
}
