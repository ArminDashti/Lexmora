# Auth module

**Package:** `internal/service` + `internal/middleware`

Handles user login, JWT issuance/validation, and default user seeding on first boot.

## Key functions

- `AuthService.EnsureDefaultUser` — creates the initial user if the table is empty
- `AuthService.Login` — validates credentials, returns JWT
- `AuthService.Register` — self-service email/password sign-up (`POST /auth/register`)
- `OAuthService` (`internal/service/oauth.go`) — Google/Microsoft OAuth2: `GET /auth/oauth/:provider` → provider callback → `AuthService.LoginWithOAuth` creates or links the account by verified email
- `AuthService.ValidateToken` — parses and verifies JWT claims
- `middleware.BearerAuth` — Gin middleware protecting `/api/v1/*` routes; accepts a JWT session token or a per-user API key (`lx_…`, Bearer or `X-API-Key`)
- `ApiKeyService` (`internal/service/apikey.go`) — creates/revokes personal API keys; only SHA-256 hashes are stored and the plaintext is returned once. API-key callers are refused admin routes and key management

Every sign-in (password, register, OAuth) records the client IP (Gin
`ClientIP()`, honoring `TRUSTED_PROXIES`) and user-agent: a snapshot on the
user row (`last_login_ip`, `last_login_user_agent`, `login_count`) plus one
row per attempt in `user_login_history` (migration 007), including failed
password attempts against known accounts. Admins can read the trail via
`GET /users/:id/login-history`.

OAuth is configured via `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` and
`MICROSOFT_CLIENT_ID`/`MICROSOFT_CLIENT_SECRET` (+ `MICROSOFT_TENANT`, default
`common`); redirect URIs are `{PUBLIC_BASE_URL}/api/v1/auth/oauth/<provider>/callback`.
`GET /auth/providers` reports which methods the login page should offer.

## Dependencies

- `repository.UserRepository`
- `golang.org/x/crypto/bcrypt` for password hashing
- `github.com/golang-jwt/jwt/v5`
