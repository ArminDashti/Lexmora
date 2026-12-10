ALTER TABLE users ADD COLUMN email TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN first_name TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_name TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('admin', 'user'));
ALTER TABLE users ADD COLUMN is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1));
-- SQLite cannot ADD COLUMN with a non-constant default when rows exist;
-- use a constant default here and backfill below (repository sets it explicitly on write).
ALTER TABLE users ADD COLUMN updated_at DATETIME NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_login_at DATETIME;

UPDATE users
SET email = CASE
    WHEN username LIKE '%@%' THEN username
    ELSE username || '@lexmora.local'
END;

UPDATE users SET updated_at = strftime('%Y-%m-%d %H:%M:%f', 'now');

CREATE UNIQUE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role_active ON users(role, is_active);
