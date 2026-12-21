CREATE INDEX IF NOT EXISTS idx_ledger_entries_created_at
	ON ledger_entries (created_at);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_profile_id
	ON ledger_entries (profile_id);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_goal_id
	ON ledger_entries (goal_id);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_related_transaction_id
	ON ledger_entries (related_transaction_id);
