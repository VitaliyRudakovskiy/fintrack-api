package repository

import (
	"context"
	"fintrack-api/internal/report"
	"fmt"
	"time"
)

func (r *ReportRepository) CategoryTotals(ctx context.Context, from, to time.Time) ([]report.CategoryTotal, error) {
	query := `
		SELECT c.id, c.name, c.type, SUM(t.amount_cents)::bigint AS total
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.cancelled_at IS NULL AND t.date >= $1 AND t.date <= $2
		GROUP BY c.id, c.name, c.type
		ORDER BY total desc, c.id
	`

	rows, err := r.db.QueryContext(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("list category totals: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	categories := make([]report.CategoryTotal, 0)
	for rows.Next() {
		var c report.CategoryTotal
		err := rows.Scan(&c.CategoryID, &c.Name, &c.Type, &c.AmountCents)
		if err != nil {
			return nil, fmt.Errorf("scan category total: %w", err)
		}
		categories = append(categories, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category totals: %w", err)
	}

	return categories, nil
}
