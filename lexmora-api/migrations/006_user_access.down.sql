DROP INDEX IF EXISTS idx_history_user_created;
ALTER TABLE history DROP COLUMN user_id;
DROP TABLE IF EXISTS user_instruction_access;
ALTER TABLE users DROP COLUMN access_initialized;
ALTER TABLE users DROP COLUMN weekly_limit;
ALTER TABLE users DROP COLUMN daily_limit;
