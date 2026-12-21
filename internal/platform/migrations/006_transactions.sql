-- журнал пользовательских и служебных транзакций
CREATE TABLE IF NOT EXISTS transactions (
	id BIGSERIAL PRIMARY KEY,
	amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
	type TEXT NOT NULL CHECK (type IN ('income', 'expense')),
	category_id BIGINT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
	date DATE NOT NULL,
	note TEXT NOT NULL DEFAULT '',
	author_id BIGINT NOT NULL REFERENCES profiles(id),
	source TEXT NOT NULL CHECK (source IN ('manual', 'savings_spend')),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
