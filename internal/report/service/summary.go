package service

import (
	"context"
	"fintrack-api/internal/category"
	"fintrack-api/internal/report"
	"fmt"
	"time"
)

func (s *ReportService) Summary(ctx context.Context, from, to time.Time) (report.Summary, error) {
	if from.IsZero() || to.IsZero() {
		return report.Summary{}, fmt.Errorf("from and to are required: %w", report.ErrValidation)
	}

	if from.After(to) {
		return report.Summary{}, fmt.Errorf("from must not be after to: %w", report.ErrValidation)
	}

	totals, err := s.repo.CategoryTotals(ctx, from, to)
	if err != nil {
		return report.Summary{}, fmt.Errorf("get category totals: %w", err)
	}

	summary := report.Summary{
		From:       from,
		To:         to,
		ByCategory: totals,
	}
	for _, total := range totals {
		switch total.Type {
		case category.Income:
			summary.IncomeCents += total.AmountCents
		case category.Expense:
			summary.ExpenseCents += total.AmountCents
		}
	}

	summary.BalanceCents = summary.IncomeCents - summary.ExpenseCents
	return summary, nil
}
