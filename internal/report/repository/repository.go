package repository

import (
	"context"
	"database/sql"
	"fintrack-api/internal/report"
	"time"
)

type Repository interface {
	CategoryTotals(ctx context.Context, from, to time.Time) ([]report.CategoryTotal, error)
}

type ReportRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

var _ Repository = (*ReportRepository)(nil)
