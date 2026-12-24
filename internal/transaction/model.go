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
	Date        time.Time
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
	Date        time.Time
	Note        string
	AuthorID    int64
	Source      string
}
