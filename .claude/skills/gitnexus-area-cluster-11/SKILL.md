---
name: gitnexus-area-cluster-11
description: "Skill for the Cluster_11 area of Lexmora. 5 symbols across 2 files."
---

# Cluster_11

5 symbols | 2 files | Cohesion: 80%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how complete, getCredits, listModels work
- Modifying cluster_11-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/openrouter.ts` | complete, doFetch, getCredits, listModels |
| `lexmora-api/cloudflare/src/transform.ts` | transform |

## Entry Points

Start here when exploring this area:

- **`complete`** (Function) — `lexmora-api/cloudflare/src/openrouter.ts:19`
- **`getCredits`** (Function) — `lexmora-api/cloudflare/src/openrouter.ts:83`
- **`listModels`** (Function) — `lexmora-api/cloudflare/src/openrouter.ts:53`
- **`transform`** (Function) — `lexmora-api/cloudflare/src/transform.ts:186`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `complete` | Function | `lexmora-api/cloudflare/src/openrouter.ts` | 19 |
| `getCredits` | Function | `lexmora-api/cloudflare/src/openrouter.ts` | 83 |
| `listModels` | Function | `lexmora-api/cloudflare/src/openrouter.ts` | 53 |
| `transform` | Function | `lexmora-api/cloudflare/src/transform.ts` | 186 |
| `doFetch` | Function | `lexmora-api/cloudflare/src/openrouter.ts` | 2 |

## How to Explore

1. `context({name: "complete"})` — see callers and callees
2. `query({search_query: "cluster_11"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
