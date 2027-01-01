package money

import "time"

const (
	ContainerPersonal = "personal"
	ContainerSavings  = "savings"
	ContainerGoal     = "goal"

	EntryIncome         = "income"
	EntryExpense        = "expense"
	EntryOpeningBalance = "opening_balance"
	EntrySavingsDeposit = "savings_deposit"
	EntrySavingsSpend   = "savings_spend"
	EntryGoalDeposit    = "goal_deposit"
	EntryGoalArchive    = "goal_archive"
	EntryReversal       = "reversal"
)

type LedgerEntry struct {
	Type                 string
	AmountCents          int64
	Container            string
	Note                 string
	AuthorID             int64
	ProfileID            *int64
	GoalID               *int64
	RelatedTransactionID *int64
	ReversalOfID         *int64
	PairEntryID          *int64
}

type SavingsDeposit struct {
	AmountCents int64
	Note        string
	ProfileID   int64
}

type Savings struct {
	BalanceCents int64
	UpdatedAt    time.Time
}

type SavingsDTO struct {
	BalanceCents int64     `json:"balance_cents"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DepositSavingsRequest struct {
	AmountCents int64  `json:"amount_cents"`
	Note        string `json:"note"`
}

type DepositSavingsDTO struct {
	ID          int64 `json:"id"`
	AmountCents int64 `json:"amount_cents"`
}

type SpendSavingsRequest struct {
	AmountCents int64  `json:"amount_cents"`
	CategoryID  int64  `json:"category_id"`
	Date        string `json:"date"`
	Note        string `json:"note"`
}

type GoalDeposit struct {
	GoalID      int64
	AmountCents int64
	Note        string
	ProfileID   int64
}

type DepositGoalRequest struct {
	AmountCents int64  `json:"amount_cents"`
	Note        string `json:"note"`
}

type DepositGoalDTO struct {
	ID          int64 `json:"id"`
	GoalID      int64 `json:"goal_id"`
	AmountCents int64 `json:"amount_cents"`
}

// ArchiveGoalRequest: без expected_cents цель закрывается с любой суммой.
type ArchiveGoalRequest struct {
	ExpectedCents *int64 `json:"expected_cents"`
}

type OpeningBalance struct {
	AmountCents int64
	Note        string
	ProfileID   int64
}

type OpeningBalanceRequest struct {
	AmountCents int64  `json:"amount_cents"`
	Note        string `json:"note"`
}

type OpeningBalanceDTO struct {
	ID          int64 `json:"id"`
	AmountCents int64 `json:"amount_cents"`
}

type Deposit struct {
	ID          int64
	AmountCents int64
	Note        string
	AuthorID    int64
	CreatedAt   time.Time
}

type DepositDTO struct {
	ID          int64     `json:"id"`
	AmountCents int64     `json:"amount_cents"`
	Note        string    `json:"note"`
	AuthorID    int64     `json:"author_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Page struct {
	Limit  int
	Offset int
}
