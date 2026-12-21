-- ключи идемпотентности для защиты повторяющихся мутирующих запросов от дублей
CREATE TABLE IF NOT EXISTS idempotency_keys (
	profile_id BIGINT NOT NULL REFERENCES profiles(id),
	operation TEXT NOT NULL DEFAULT '',
	idempotency_key TEXT NOT NULL DEFAULT '',
	request_hash TEXT NOT NULL DEFAULT '',
	resource_type TEXT DEFAULT '',
	resource_id BIGINT NULL,
	response_status INT,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	expires_at TIMESTAMPTZ NOT NULL,
	CONSTRAINT uq_idempotency_keys_profile_op_key UNIQUE (profile_id, operation, idempotency_key)
);
