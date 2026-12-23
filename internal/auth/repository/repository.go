package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/auth"
	"time"
)

type Repository interface {
	Create(ctx context.Context, profileId int64, tokenHash string, expiresAt, createdAt time.Time) (auth.Token, error)
	GetByHash(ctx context.Context, tokenHash string, now time.Time) (auth.Token, error)
	DeleteByHash(ctx context.Context, tokenHash string) error
	DeleteByProfileID(ctx context.Context, profileID int64) error
	TouchLastUsed(ctx context.Context, id int64, at time.Time) error
}

type AuthRepository struct {
	db *sql.DB
}

var _ Repository = (*AuthRepository)(nil)

func NewRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}
