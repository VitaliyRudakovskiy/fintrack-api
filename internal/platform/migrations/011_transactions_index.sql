CREATE INDEX IF NOT EXISTS idx_transactions_date_id_desc
	ON transactions (date DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_transactions_author_date_id_desc
	ON transactions (author_id, date DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_transactions_category_date
	ON transactions (category_id, date DESC);
