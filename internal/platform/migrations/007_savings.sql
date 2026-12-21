-- общие накопления (без конкретной цели) - singleton-копилка
CREATE TABLE IF NOT EXISTS savings (
	id BIGINT PRIMARY KEY CHECK (id = 1),
	balance_cents BIGINT NOT NULL CHECK (balance_cents >= 0),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO savings (id, balance_cents)
VALUES (1, 0)
ON CONFLICT (id) DO NOTHING;
