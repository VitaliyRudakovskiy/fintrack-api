package service

import (
	"context"
	"fintrack-api/internal/report"
	"fintrack-api/internal/report/repository"
	"time"
)

type Service interface {
	Summary(ctx context.Context, from, to time.Time) (report.Summary, error)
}

type ReportService struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *ReportService {
	return &ReportService{
		repo: repo,
	}
}

var _ Service = (*ReportService)(nil)
