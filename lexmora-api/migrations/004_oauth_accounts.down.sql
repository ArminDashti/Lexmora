DROP INDEX IF EXISTS idx_users_oauth_subject;
ALTER TABLE users DROP COLUMN email_verified;
ALTER TABLE users DROP COLUMN oauth_subject;
ALTER TABLE users DROP COLUMN auth_provider;
