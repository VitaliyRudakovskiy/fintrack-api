package money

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
}
