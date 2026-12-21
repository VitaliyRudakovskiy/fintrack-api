package service

import (
	"fintrack-api/internal/profile/repository"
	"strings"
	"time"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type ProfileService struct {
	repo   repository.Repository
	hasher PasswordHasher
	now    func() time.Time
}

func NewProfileService(repo repository.Repository, hasher PasswordHasher) *ProfileService {
	return &ProfileService{
		repo:   repo,
		hasher: hasher,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func normalizeLogin(login string) string {
	return strings.ToLower(strings.TrimSpace(login))
}
