---
name: gitnexus-area-service
description: "Skill for the Service area of Lexmora. 148 symbols across 34 files."
---

# Service

148 symbols | 34 files | Cohesion: 81%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how TestNormalizeLoginInfo, TestNormalizeEmail, TestNormalizeRoleAndPassword work
- Modifying service-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/internal/service/transform.go` | NewHistoryService, NewStatsService, NewTransformService, buildInstructionKey, normalizeDirection (+17) |
| `lexmora-api/internal/service/instruction.go` | NewInstructionService, Get, isUpgradeableDefault, BuildPrompt, EnsureDefaults (+12) |
| `lexmora-api/internal/repository/user.go` | boolToInt, scanUser, CountActiveAdmins, Create, GetByEmail (+8) |
| `lexmora-api/internal/service/auth.go` | normalizeLoginInfo, EnsureAdminUser, Login, LoginWithOAuth, Register (+4) |
| `lexmora-api/internal/service/user.go` | normalizeEmail, normalizeRole, ptr, validatePassword, Create (+3) |
| `lexmora-api/internal/service/opencode_go.go` | NewOpenCodeGoClient, trimModelFences, Complete, ListModels, completeChat (+3) |
| `lexmora-api/internal/service/oauth.go` | NewOAuthService, parseGoogleUserInfo, parseMicrosoftUserInfo, splitName, Exchange (+1) |
| `lexmora-api/internal/repository/instruction.go` | NewInstructionRepository, Delete, Get, Upsert, List |
| `lexmora-api/internal/repository/apikey.go` | NewApiKeyRepository, scanApiKey, Create, GetByHash, TouchLastUsed |
| `lexmora-api/internal/repository/history.go` | NewHistoryRepository, MetadataJSON, Create, BumpQuizShown |

## Entry Points

Start here when exploring this area:

- **`TestNormalizeLoginInfo`** (Function) — `lexmora-api/internal/service/auth_login_info_test.go:104`
- **`TestNormalizeEmail`** (Function) — `lexmora-api/internal/service/user_test.go:7`
- **`TestNormalizeRoleAndPassword`** (Function) — `lexmora-api/internal/service/user_test.go:22`
- **`Load`** (Function) — `lexmora-api/internal/config/config.go:43`
- **`Open`** (Function) — `lexmora-api/internal/db/db.go:21`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `TestNormalizeLoginInfo` | Function | `lexmora-api/internal/service/auth_login_info_test.go` | 104 |
| `TestNormalizeEmail` | Function | `lexmora-api/internal/service/user_test.go` | 7 |
| `TestNormalizeRoleAndPassword` | Function | `lexmora-api/internal/service/user_test.go` | 22 |
| `Load` | Function | `lexmora-api/internal/config/config.go` | 43 |
| `Open` | Function | `lexmora-api/internal/db/db.go` | 21 |
| `RunMigrations` | Function | `lexmora-api/internal/db/db.go` | 36 |
| `New` | Function | `lexmora-api/internal/handler/handler.go` | 31 |
| `NewHistoryRepository` | Function | `lexmora-api/internal/repository/history.go` | 20 |
| `NewInstructionRepository` | Function | `lexmora-api/internal/repository/instruction.go` | 15 |
| `NewSettingsRepository` | Function | `lexmora-api/internal/repository/settings.go` | 15 |
| `NewGeminiClient` | Function | `lexmora-api/internal/service/gemini.go` | 22 |
| `TestHistoryFeedback` | Function | `lexmora-api/internal/service/history_feedback_test.go` | 13 |
| `NewInstructionService` | Function | `lexmora-api/internal/service/instruction.go` | 17 |
| `NewOAuthService` | Function | `lexmora-api/internal/service/oauth.go` | 46 |
| `TestOAuthServiceProvidersAndAuthorizeURL` | Function | `lexmora-api/internal/service/oauth_test.go` | 48 |
| `NewOpenCodeGoClient` | Function | `lexmora-api/internal/service/opencode_go.go` | 27 |
| `NewOpenRouterClient` | Function | `lexmora-api/internal/service/openrouter.go` | 22 |
| `NewQuizService` | Function | `lexmora-api/internal/service/quiz.go` | 25 |
| `NewSettingsService` | Function | `lexmora-api/internal/service/settings.go` | 13 |
| `NewHistoryService` | Function | `lexmora-api/internal/service/transform.go` | 717 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `Register → LoginInfo` | cross_community | 6 |
| `Register → BoolToInt` | cross_community | 6 |
| `Transform → Do` | cross_community | 6 |
| `Transform → ChatMessage` | cross_community | 6 |
| `Transform → Get` | cross_community | 6 |
| `CreateQuiz → TitleSlug` | cross_community | 6 |
| `OAuthCallback → SplitName` | cross_community | 5 |
| `OAuthCallback → OAuthUserInfo` | cross_community | 5 |
| `Register → JwtClaims` | cross_community | 5 |
| `Register → LoginRecordInput` | cross_community | 5 |

## How to Explore

1. `context({name: "TestNormalizeLoginInfo"})` — see callers and callees
2. `query({search_query: "service"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
