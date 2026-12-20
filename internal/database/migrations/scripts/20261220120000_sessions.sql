-- Login sessions: one row per browser a user is logged in from. The token in
-- the cookie is stored only as a SHA-256 hash, with when it expires and when
-- it was last used (RFC 3339 text, UTC).
CREATE TABLE IF NOT EXISTS sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    user_agent TEXT NOT NULL DEFAULT '',
    last_seen TEXT NOT NULL DEFAULT '',
    expires_at TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS sessions_user ON sessions(user_id);

-- Going's JWT login kept one session id per user here; sessions replace it.
ALTER TABLE users DROP COLUMN sessiontoken;
