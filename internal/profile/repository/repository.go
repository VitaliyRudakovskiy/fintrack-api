package repository

import (
	"context"
	"database/sql"
	p "fintrack-api/internal/profile"
	"time"
)

type Repository interface {
	Create(ctx context.Context, data p.CreateProfile) (p.Profile, error)
	List(ctx context.Context) ([]p.Profile, error)
	ListSummary(ctx context.Context) ([]p.ProfileDTO, error)
	GetByID(ctx context.Context, id int64) (p.Profile, error)
	GetByLogin(ctx context.Context, login string) (p.Profile, error)
	UpdatePasswordHash(ctx context.Context, id int64, hash string, updatedAt time.Time) (p.Profile, error)
}

type ProfileRepository struct {
	db *sql.DB
}

var _ Repository = (*ProfileRepository)(nil)

func NewRepository(db *sql.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}
