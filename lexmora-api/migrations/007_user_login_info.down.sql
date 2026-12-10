DROP INDEX IF EXISTS idx_user_login_history_user_created;
DROP TABLE IF EXISTS user_login_history;
ALTER TABLE users DROP COLUMN login_count;
ALTER TABLE users DROP COLUMN last_login_user_agent;
ALTER TABLE users DROP COLUMN last_login_ip;
