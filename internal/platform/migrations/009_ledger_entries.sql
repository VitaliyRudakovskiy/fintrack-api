-- append-only журнал всех денежных операций
-- источник истины по движению средств между контейнерами, включая reversal
CREATE TABLE IF NOT EXISTS ledger_entries (
	id BIGSERIAL PRIMARY KEY,
	type TEXT NOT NULL CHECK (type IN ('income', 'expense', 'opening_balance', 'savings_deposit', 'savings_spend', 'goal_deposit', 'goal_archive', 'reversal')),
	amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
	container TEXT NOT NULL CHECK (container IN ('personal', 'savings', 'goal')),
	-- author_id = кто выполнил действие
	author_id BIGINT NOT NULL REFERENCES profiles(id),
	-- profile_id = чей баланс затрагивается действием
	profile_id BIGINT NULL REFERENCES profiles(id),
	goal_id BIGINT NULL REFERENCES savings_goals(id),
	related_transaction_id BIGINT NULL REFERENCES transactions(id),
	reversal_of_id BIGINT NULL REFERENCES ledger_entries(id),
	note TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
