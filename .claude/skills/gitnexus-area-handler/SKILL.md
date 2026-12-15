---
name: gitnexus-area-handler
description: "Skill for the Handler area of Lexmora. 50 symbols across 16 files."
---

# Handler

50 symbols | 16 files | Cohesion: 62%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how CreateApiKey, ListApiKeys, RevokeApiKey work
- Modifying handler-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/internal/handler/auth.go` | fail, OAuthCallback, OAuthStart, frontendURLFor, oauthRedirectURI (+5) |
| `lexmora-api/internal/handler/transform.go` | DeleteHistory, isAdminCaller, parseDayBound, parseTypeFilters, queryInt (+3) |
| `lexmora-api/internal/handler/users.go` | actorID, UpdateUser, CreateUser, ResetUserPassword, parseIntQuery (+1) |
| `lexmora-api/internal/handler/apikeys.go` | requirePasswordSession, CreateApiKey, ListApiKeys, RevokeApiKey |
| `lexmora-api/internal/service/oauth.go` | AuthorizeURL, config, Providers |
| `lexmora-api/internal/handler/settings.go` | ClearData, GetSettings, SearchModels |
| `lexmora-api/internal/repository/apikey.go` | Delete, ListByUser |
| `lexmora-api/internal/service/apikey.go` | List, Revoke |
| `lexmora-api/internal/handler/handler.go` | handleError, parseUUIDParam |
| `lexmora-api/internal/service/settings.go` | ClearAllData, Get |

## Entry Points

Start here when exploring this area:

- **`CreateApiKey`** (Method) — `lexmora-api/internal/handler/apikeys.go:27`
- **`ListApiKeys`** (Method) — `lexmora-api/internal/handler/apikeys.go:44`
- **`RevokeApiKey`** (Method) — `lexmora-api/internal/handler/apikeys.go:56`
- **`UpdateUser`** (Method) — `lexmora-api/internal/handler/users.go:82`
- **`Delete`** (Method) — `lexmora-api/internal/repository/apikey.go:84`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `CreateApiKey` | Method | `lexmora-api/internal/handler/apikeys.go` | 27 |
| `ListApiKeys` | Method | `lexmora-api/internal/handler/apikeys.go` | 44 |
| `RevokeApiKey` | Method | `lexmora-api/internal/handler/apikeys.go` | 56 |
| `UpdateUser` | Method | `lexmora-api/internal/handler/users.go` | 82 |
| `Delete` | Method | `lexmora-api/internal/repository/apikey.go` | 84 |
| `ListByUser` | Method | `lexmora-api/internal/repository/apikey.go` | 47 |
| `List` | Method | `lexmora-api/internal/service/apikey.go` | 81 |
| `Revoke` | Method | `lexmora-api/internal/service/apikey.go` | 86 |
| `OAuthCallback` | Method | `lexmora-api/internal/handler/auth.go` | 136 |
| `OAuthStart` | Method | `lexmora-api/internal/handler/auth.go` | 115 |
| `AuthorizeURL` | Method | `lexmora-api/internal/service/oauth.go` | 83 |
| `Login` | Method | `lexmora-api/internal/handler/auth.go` | 28 |
| `Register` | Method | `lexmora-api/internal/handler/auth.go` | 59 |
| `ClearData` | Method | `lexmora-api/internal/handler/settings.go` | 50 |
| `CreateUser` | Method | `lexmora-api/internal/handler/users.go` | 59 |
| `ClearAllData` | Method | `lexmora-api/internal/repository/settings.go` | 64 |
| `ClearAllData` | Method | `lexmora-api/internal/service/settings.go` | 25 |
| `DeleteHistory` | Method | `lexmora-api/internal/handler/transform.go` | 152 |
| `ResetUserPassword` | Method | `lexmora-api/internal/handler/users.go` | 107 |
| `Delete` | Method | `lexmora-api/internal/repository/history.go` | 174 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `Register → LoginInfo` | cross_community | 6 |
| `Register → BoolToInt` | cross_community | 6 |
| `Transform → Do` | cross_community | 6 |
| `Transform → ChatMessage` | cross_community | 6 |
| `Transform → Get` | cross_community | 6 |
| `OAuthCallback → SplitName` | cross_community | 5 |
| `OAuthCallback → OAuthUserInfo` | cross_community | 5 |
| `Register → JwtClaims` | cross_community | 5 |
| `Register → LoginRecordInput` | cross_community | 5 |
| `Transform → GeminiContent` | cross_community | 5 |

## How to Explore

1. `context({name: "CreateApiKey"})` — see callers and callees
2. `query({search_query: "handler"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
