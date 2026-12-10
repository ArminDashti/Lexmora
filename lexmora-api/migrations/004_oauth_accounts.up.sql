ALTER TABLE users ADD COLUMN auth_provider TEXT NOT NULL DEFAULT 'password' CHECK (auth_provider IN ('password', 'google', 'microsoft'));
ALTER TABLE users ADD COLUMN oauth_subject TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN email_verified INTEGER NOT NULL DEFAULT 0 CHECK (email_verified IN (0, 1));

CREATE UNIQUE INDEX idx_users_oauth_subject ON users(auth_provider, oauth_subject) WHERE oauth_subject <> '';
