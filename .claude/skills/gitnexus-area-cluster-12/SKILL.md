---
name: gitnexus-area-cluster-12
description: "Skill for the Cluster_12 area of Lexmora. 3 symbols across 1 files."
---

# Cluster_12

3 symbols | 1 files | Cohesion: 100%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how createQuiz work
- Modifying cluster_12-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/quiz.ts` | createQuiz, pickNext, quizPromptAnswer |

## Entry Points

Start here when exploring this area:

- **`createQuiz`** (Function) — `lexmora-api/cloudflare/src/quiz.ts:43`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `createQuiz` | Function | `lexmora-api/cloudflare/src/quiz.ts` | 43 |
| `pickNext` | Function | `lexmora-api/cloudflare/src/quiz.ts` | 19 |
| `quizPromptAnswer` | Function | `lexmora-api/cloudflare/src/quiz.ts` | 11 |

## How to Explore

1. `context({name: "createQuiz"})` — see callers and callees
2. `query({search_query: "cluster_12"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
