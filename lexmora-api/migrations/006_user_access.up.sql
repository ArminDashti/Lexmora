ALTER TABLE users ADD COLUMN daily_limit INTEGER NOT NULL DEFAULT 0 CHECK (daily_limit >= 0);
ALTER TABLE users ADD COLUMN weekly_limit INTEGER NOT NULL DEFAULT 0 CHECK (weekly_limit >= 0);
ALTER TABLE users ADD COLUMN access_initialized INTEGER NOT NULL DEFAULT 0 CHECK (access_initialized IN (0, 1));

CREATE TABLE user_instruction_access (
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    instruction_key TEXT NOT NULL,
    PRIMARY KEY (user_id, instruction_key)
);

ALTER TABLE history ADD COLUMN user_id TEXT REFERENCES users(id) ON DELETE SET NULL;
CREATE INDEX idx_history_user_created ON history(user_id, created_at DESC);

-- Grandfather existing non-admin users: keep access to every instruction
-- that exists today. Users created afterwards are seeded in Go code.
INSERT OR IGNORE INTO user_instruction_access (user_id, instruction_key)
SELECT u.id, i.key
FROM users u CROSS JOIN instructions i
WHERE u.role <> 'admin';

UPDATE users SET access_initialized = 1
WHERE role <> 'admin'
  AND EXISTS (SELECT 1 FROM instructions);
