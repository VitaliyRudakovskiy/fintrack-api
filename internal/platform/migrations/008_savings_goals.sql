-- накопления (на конкретную цель)
CREATE TABLE IF NOT EXISTS savings_goals (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	target_cents BIGINT NULL CHECK (target_cents IS NULL OR target_cents > 0),
	current_cents BIGINT NOT NULL DEFAULT 0 CHECK (current_cents >= 0),
	status TEXT NOT NULL CHECK (status IN ('active', 'archived')) DEFAULT 'active',
	archived_amount_cents BIGINT NULL CHECK (archived_amount_cents IS NULL OR archived_amount_cents >= 0),
	archived_at TIMESTAMPTZ NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
