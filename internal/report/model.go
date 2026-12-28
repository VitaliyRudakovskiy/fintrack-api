package report

import "time"

type CategoryTotal struct {
	CategoryID  int64
	Name        string
	Type        string
	AmountCents int64
}

type Summary struct {
	From         time.Time
	To           time.Time
	IncomeCents  int64
	ExpenseCents int64
	BalanceCents int64
	ByCategory   []CategoryTotal
}

type SummaryDTO struct {
	From         string             `json:"from"`
	To           string             `json:"to"`
	IncomeCents  int64              `json:"income_cents"`
	ExpenseCents int64              `json:"expense_cents"`
	BalanceCents int64              `json:"balance_cents"`
	ByCategory   []CategoryTotalDTO `json:"by_category"`
}

type CategoryTotalDTO struct {
	CategoryID  int64  `json:"category_id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	AmountCents int64  `json:"amount_cents"`
}
