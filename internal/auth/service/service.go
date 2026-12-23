package service

import (
	"context"
	"fintrack-api/internal/auth"
	r "fintrack-api/internal/auth/repository"
	p "fintrack-api/internal/profile"
	"log/slog"
	"time"
)

type Service interface {
	Login(ctx context.Context, login, password string) (auth.LoginResult, error)
	Authenticate(ctx context.Context, rawToken string) (int64, error)
	Logout(ctx context.Context, rawToken string) error
	Me(ctx context.Context, profileID int64) (p.Profile, error)
}

type ProfileService interface {
	GetByLogin(ctx context.Context, login string) (p.Profile, error)
	GetByID(ctx context.Context, id int64) (p.Profile, error)
}

type AuthService struct {
	repo     r.Repository
	logger   *slog.Logger
	profiles ProfileService
	now      func() time.Time
}

func NewService(repo r.Repository, logger *slog.Logger, profiles ProfileService) *AuthService {
	return &AuthService{
		repo:     repo,
		logger:   logger,
		profiles: profiles,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

var _ Service = (*AuthService)(nil)
