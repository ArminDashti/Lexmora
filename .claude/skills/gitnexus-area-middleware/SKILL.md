---
name: gitnexus-area-middleware
description: "Skill for the Middleware area of Lexmora. 9 symbols across 4 files."
---

# Middleware

9 symbols | 4 files | Cohesion: 74%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how BearerAuth, IsApiKeyToken, RequireAdmin work
- Modifying middleware-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/internal/middleware/auth.go` | BearerAuth, bearerToken, unauthorized, RequireAdmin, forbidden |
| `lexmora-api/internal/service/auth.go` | ValidateToken, CurrentUser |
| `lexmora-api/internal/service/apikey.go` | IsApiKeyToken |
| `lexmora-api/internal/handler/auth.go` | Me |

## Entry Points

Start here when exploring this area:

- **`BearerAuth`** (Function) — `lexmora-api/internal/middleware/auth.go:30`
- **`IsApiKeyToken`** (Function) — `lexmora-api/internal/service/apikey.go:27`
- **`RequireAdmin`** (Function) — `lexmora-api/internal/middleware/auth.go:73`
- **`ValidateToken`** (Method) — `lexmora-api/internal/service/auth.go:307`
- **`Me`** (Method) — `lexmora-api/internal/handler/auth.go:82`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `BearerAuth` | Function | `lexmora-api/internal/middleware/auth.go` | 30 |
| `IsApiKeyToken` | Function | `lexmora-api/internal/service/apikey.go` | 27 |
| `RequireAdmin` | Function | `lexmora-api/internal/middleware/auth.go` | 73 |
| `ValidateToken` | Method | `lexmora-api/internal/service/auth.go` | 307 |
| `Me` | Method | `lexmora-api/internal/handler/auth.go` | 82 |
| `CurrentUser` | Method | `lexmora-api/internal/service/auth.go` | 284 |
| `bearerToken` | Function | `lexmora-api/internal/middleware/auth.go` | 13 |
| `unauthorized` | Function | `lexmora-api/internal/middleware/auth.go` | 20 |
| `forbidden` | Function | `lexmora-api/internal/middleware/auth.go` | 75 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `BearerAuth → ScanApiKey` | cross_community | 4 |
| `BearerAuth → ScanUser` | cross_community | 4 |
| `RequireAdmin → ScanUser` | cross_community | 4 |
| `Me → ScanUser` | cross_community | 4 |
| `BearerAuth → HashApiKeyToken` | cross_community | 3 |
| `BearerAuth → TouchLastUsed` | cross_community | 3 |
| `RequireAdmin → APIError` | intra_community | 3 |
| `BearerAuth → JwtClaims` | intra_community | 3 |
| `Me → APIError` | cross_community | 3 |

## How to Explore

1. `context({name: "BearerAuth"})` — see callers and callees
2. `query({search_query: "middleware"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
