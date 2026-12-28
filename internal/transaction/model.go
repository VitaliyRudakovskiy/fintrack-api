package transaction

import "time"

const (
	SourceManual       = "manual"
	SourceSavingsSpend = "savings_spend"
)

type Transaction struct {
	ID          int64
	AmountCents int64
	Type        string
	CategoryID  int64
	Date        string
	Note        string
	AuthorID    int64
	Source      string
	CreatedAt   time.Time
	CancelledAt *time.Time
}

type Filter struct {
	From       *time.Time
	To         *time.Time
	Type       *string
	CategoryID *int64
	AuthorID   *int64
	Limit      int
	Offset     int
}

type CreateTransaction struct {
	AmountCents int64
	Type        string
	CategoryID  int64
	Date        string
	Note        string
	AuthorID    int64
	Source      string
}

type CreateTransactionRequest struct {
	AmountCents int64     `json:"amount_cents"`
	Type        string    `json:"type"`
	CategoryID  int64     `json:"category_id"`
	Date        time.Time `json:"date"`
	Note        string    `json:"note"`
}

type TransactionDTO struct {
	ID          int64     `json:"id"`
	AmountCents int64     `json:"amount_cents"`
	Type        string    `json:"type"`
	CategoryID  int64     `json:"category_id"`
	Date        time.Time `json:"date"`
	Note        string    `json:"note"`
	AuthorID    int64     `json:"author_id"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
}
