-- хешированные bearer-токены доступа, привязанные к профилю
CREATE TABLE IF NOT EXISTS api_tokens (
	id BIGSERIAL PRIMARY KEY,
	token_hash TEXT NOT NULL UNIQUE,
	expires_at TIMESTAMPTZ NOT NULL,
	last_used_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	profile_id BIGINT NOT NULL REFERENCES profiles(id) ON DELETE CASCADE
);
