# Auth module

**Package:** `internal/service` + `internal/middleware`

Handles user login, JWT issuance/validation, and default user seeding on first boot.

## Key functions

- `AuthService.EnsureDefaultUser` — creates the initial user if the table is empty
- `AuthService.Login` — validates credentials, returns JWT
- `AuthService.Register` — self-service email/password sign-up (`POST /auth/register`)
- `OAuthService` (`internal/service/oauth.go`) — Google/Microsoft OAuth2: `GET /auth/oauth/:provider` → provider callback → `AuthService.LoginWithOAuth` creates or links the account by verified email
- `AuthService.ValidateToken` — parses and verifies JWT claims
- `middleware.JWTAuth` — Gin middleware protecting `/api/v1/*` routes

OAuth is configured via `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` and
`MICROSOFT_CLIENT_ID`/`MICROSOFT_CLIENT_SECRET` (+ `MICROSOFT_TENANT`, default
`common`); redirect URIs are `{PUBLIC_BASE_URL}/api/v1/auth/oauth/<provider>/callback`.
`GET /auth/providers` reports which methods the login page should offer.

## Dependencies

- `repository.UserRepository`
- `golang.org/x/crypto/bcrypt` for password hashing
- `github.com/golang-jwt/jwt/v5`
