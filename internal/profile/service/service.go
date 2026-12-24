package service

import (
	"context"
	p "fintrack-api/internal/profile"
	"fintrack-api/internal/profile/repository"
	"strings"
	"time"
)

type Service interface {
	Create(ctx context.Context, in p.CreateProfileInput) (p.Profile, error)
	GetByID(ctx context.Context, id int64) (p.Profile, error)
	GetByLogin(ctx context.Context, login string) (p.Profile, error)
	List(ctx context.Context) ([]p.Profile, error)
	ListSummary(ctx context.Context) ([]p.ProfileDTO, error)
	ResetPassword(ctx context.Context, id int64, newPassword string) (p.Profile, error)
}

type TokenRevoker interface {
	DeleteByProfileID(ctx context.Context, profileID int64) error
}

type ProfileService struct {
	repo   repository.Repository
	tokens TokenRevoker
	now    func() time.Time
}

func NewService(repo repository.Repository, tokens TokenRevoker) *ProfileService {
	return &ProfileService{
		repo:   repo,
		tokens: tokens,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func normalizeLogin(login string) string {
	return strings.ToLower(strings.TrimSpace(login))
}

var _ Service = (*ProfileService)(nil)
