package repository

import (
	"context"
	"fintrack-api/internal/transaction"
	"fmt"
	"strings"
)

func (r *TransactionRepository) List(ctx context.Context, filter transaction.Filter) ([]transaction.Transaction, error) {
	conditions, arguments := getFilters(filter)
	arguments = append(arguments, filter.Limit, filter.Offset)

	query := fmt.Sprintf(
		"SELECT %s FROM transactions WHERE %s ORDER BY date DESC, id DESC LIMIT $%d OFFSET $%d", transactionColumns,
		strings.Join(conditions, " AND "),
		len(arguments)-1,
		len(arguments),
	)

	rows, err := r.db.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	transactions := make([]transaction.Transaction, 0)
	for rows.Next() {
		tran, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		transactions = append(transactions, tran)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}

	return transactions, nil
}

func getFilters(filter transaction.Filter) ([]string, []any) {
	conditions := []string{"cancelled_at IS NULL"}
	arguments := []any{}

	if filter.Type != nil {
		arguments = append(arguments, *filter.Type)
		conditions = append(conditions, fmt.Sprintf("type = $%d", len(arguments)))
	}

	if filter.CategoryID != nil {
		arguments = append(arguments, *filter.CategoryID)
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", len(arguments)))
	}

	if filter.AuthorID != nil {
		arguments = append(arguments, *filter.AuthorID)
		conditions = append(conditions, fmt.Sprintf("author_id = $%d", len(arguments)))
	}

	if filter.From != nil {
		arguments = append(arguments, *filter.From)
		conditions = append(conditions, fmt.Sprintf("date >= $%d", len(arguments)))
	}

	if filter.To != nil {
		arguments = append(arguments, *filter.To)
		conditions = append(conditions, fmt.Sprintf("date <= $%d", len(arguments)))
	}

	return conditions, arguments
}
