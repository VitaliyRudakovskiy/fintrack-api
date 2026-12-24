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
