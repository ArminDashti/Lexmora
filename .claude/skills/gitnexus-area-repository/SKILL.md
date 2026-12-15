---
name: gitnexus-area-repository
description: "Skill for the Repository area of Lexmora. 33 symbols across 12 files."
---

# Repository

33 symbols | 12 files | Cohesion: 73%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how FormatDateTime, TestHistoryMode, TimeText work
- Modifying repository-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/internal/repository/history.go` | enrichHistory, historyMode, titleSlug, ListForQuiz, appendHistoryTypeFilter (+7) |
| `lexmora-api/internal/repository/history_feedback.go` | GetReaction, ReactionCounts, SetReaction, historyExists |
| `lexmora-api/internal/service/transform.go` | List, startOfDay, Get, Get |
| `lexmora-api/internal/handler/history_feedback.go` | currentUserID, optionalUserID, SetReaction |
| `lexmora-api/internal/handler/transform.go` | GetStats, GetHistory |
| `lexmora-api/internal/repository/settings.go` | Get, Update |
| `lexmora-api/internal/service/history_feedback.go` | React |
| `lexmora-api/internal/domain/models.go` | FormatDateTime |
| `lexmora-api/internal/repository/history_mode_test.go` | TestHistoryMode |
| `lexmora-api/internal/db/db.go` | TimeText |

## Entry Points

Start here when exploring this area:

- **`FormatDateTime`** (Function) — `lexmora-api/internal/domain/models.go:315`
- **`TestHistoryMode`** (Function) — `lexmora-api/internal/repository/history_mode_test.go:4`
- **`TimeText`** (Function) — `lexmora-api/internal/db/db.go:17`
- **`SetReaction`** (Method) — `lexmora-api/internal/handler/history_feedback.go:33`
- **`GetReaction`** (Method) — `lexmora-api/internal/repository/history_feedback.go:25`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `FormatDateTime` | Function | `lexmora-api/internal/domain/models.go` | 315 |
| `TestHistoryMode` | Function | `lexmora-api/internal/repository/history_mode_test.go` | 4 |
| `TimeText` | Function | `lexmora-api/internal/db/db.go` | 17 |
| `SetReaction` | Method | `lexmora-api/internal/handler/history_feedback.go` | 33 |
| `GetReaction` | Method | `lexmora-api/internal/repository/history_feedback.go` | 25 |
| `ReactionCounts` | Method | `lexmora-api/internal/repository/history_feedback.go` | 36 |
| `SetReaction` | Method | `lexmora-api/internal/repository/history_feedback.go` | 51 |
| `React` | Method | `lexmora-api/internal/service/history_feedback.go` | 12 |
| `ListForQuiz` | Method | `lexmora-api/internal/repository/history.go` | 253 |
| `Count` | Method | `lexmora-api/internal/repository/history.go` | 230 |
| `List` | Method | `lexmora-api/internal/repository/history.go` | 100 |
| `List` | Method | `lexmora-api/internal/service/transform.go` | 721 |
| `GetStats` | Method | `lexmora-api/internal/handler/transform.go` | 165 |
| `CountByPeriod` | Method | `lexmora-api/internal/repository/history.go` | 199 |
| `Get` | Method | `lexmora-api/internal/service/transform.go` | 773 |
| `GetHistory` | Method | `lexmora-api/internal/handler/transform.go` | 137 |
| `GetByID` | Method | `lexmora-api/internal/repository/history.go` | 91 |
| `Get` | Method | `lexmora-api/internal/service/transform.go` | 749 |
| `PatchSettings` | Method | `lexmora-api/internal/handler/settings.go` | 29 |
| `Get` | Method | `lexmora-api/internal/repository/settings.go` | 19 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `GetHistory → TitleSlug` | cross_community | 7 |
| `GetHistory → FormatDateTime` | cross_community | 6 |
| `CreateQuiz → TitleSlug` | cross_community | 6 |
| `CreateQuiz → FormatDateTime` | cross_community | 5 |
| `SetReaction → ReactionCounts` | intra_community | 4 |
| `SetReaction → HistoryExists` | intra_community | 4 |
| `SetReaction → ReactionResult` | intra_community | 4 |
| `PatchSettings → Get` | intra_community | 4 |
| `GetHistory → ViewerIDString` | intra_community | 4 |
| `GetStats → TimeText` | cross_community | 4 |

## How to Explore

1. `context({name: "FormatDateTime"})` — see callers and callees
2. `query({search_query: "repository"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
