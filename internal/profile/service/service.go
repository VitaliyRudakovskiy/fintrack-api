package service

import (
	"fintrack-api/internal/profile/repository"
	"strings"
	"time"
)

type ProfileService struct {
	repo repository.Repository
	now  func() time.Time
}

func NewProfileService(repo repository.Repository) *ProfileService {
	return &ProfileService{
		repo: repo,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func normalizeLogin(login string) string {
	return strings.ToLower(strings.TrimSpace(login))
}
