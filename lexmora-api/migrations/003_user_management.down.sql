DROP INDEX IF EXISTS idx_users_role_active;
DROP INDEX IF EXISTS idx_users_email;
ALTER TABLE users DROP COLUMN last_login_at;
ALTER TABLE users DROP COLUMN updated_at;
ALTER TABLE users DROP COLUMN is_active;
ALTER TABLE users DROP COLUMN role;
ALTER TABLE users DROP COLUMN last_name;
ALTER TABLE users DROP COLUMN first_name;
ALTER TABLE users DROP COLUMN email;
