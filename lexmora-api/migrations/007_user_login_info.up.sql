-- Last successful login snapshot on the user row (shown in admin user list).
ALTER TABLE users ADD COLUMN last_login_ip TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_login_user_agent TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN login_count INTEGER NOT NULL DEFAULT 0 CHECK (login_count >= 0);

-- Audit trail of every login attempt against a known account (successful
-- and failed), newest first.
CREATE TABLE user_login_history (
    id            TEXT PRIMARY KEY,
    user_id       TEXT REFERENCES users(id) ON DELETE SET NULL,
    ip_address    TEXT NOT NULL DEFAULT '',
    user_agent    TEXT NOT NULL DEFAULT '',
    auth_provider TEXT NOT NULL DEFAULT '',
    successful    INTEGER NOT NULL DEFAULT 1 CHECK (successful IN (0, 1)),
    created_at    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now'))
);
CREATE INDEX idx_user_login_history_user_created ON user_login_history(user_id, created_at DESC);
