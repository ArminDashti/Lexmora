---
name: gitnexus-area-cluster-15
description: "Skill for the Cluster_15 area of Lexmora. 5 symbols across 1 files."
---

# Cluster_15

5 symbols | 1 files | Cohesion: 89%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how enrichHistory, formatDateTime, pad work
- Modifying cluster_15-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/types.ts` | enrichHistory, formatDateTime, pad, historyMode, title |

## Entry Points

Start here when exploring this area:

- **`enrichHistory`** (Function) — `lexmora-api/cloudflare/src/types.ts:106`
- **`formatDateTime`** (Function) — `lexmora-api/cloudflare/src/types.ts:66`
- **`pad`** (Function) — `lexmora-api/cloudflare/src/types.ts:69`
- **`historyMode`** (Function) — `lexmora-api/cloudflare/src/types.ts:76`
- **`title`** (Function) — `lexmora-api/cloudflare/src/types.ts:98`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `enrichHistory` | Function | `lexmora-api/cloudflare/src/types.ts` | 106 |
| `formatDateTime` | Function | `lexmora-api/cloudflare/src/types.ts` | 66 |
| `pad` | Function | `lexmora-api/cloudflare/src/types.ts` | 69 |
| `historyMode` | Function | `lexmora-api/cloudflare/src/types.ts` | 76 |
| `title` | Function | `lexmora-api/cloudflare/src/types.ts` | 98 |

## How to Explore

1. `context({name: "enrichHistory"})` — see callers and callees
2. `query({search_query: "cluster_15"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
