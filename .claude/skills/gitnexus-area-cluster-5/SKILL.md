---
name: gitnexus-area-cluster-5
description: "Skill for the Cluster_5 area of Lexmora. 4 symbols across 2 files."
---

# Cluster_5

4 symbols | 2 files | Cohesion: 100%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how createToken, validateToken work
- Modifying cluster_5-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/auth.ts` | createToken, secretKey, validateToken |
| `lexmora-api/cloudflare/src/index.ts` | requireAuth |

## Entry Points

Start here when exploring this area:

- **`createToken`** (Function) — `lexmora-api/cloudflare/src/auth.ts:16`
- **`validateToken`** (Function) — `lexmora-api/cloudflare/src/auth.ts:29`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `createToken` | Function | `lexmora-api/cloudflare/src/auth.ts` | 16 |
| `validateToken` | Function | `lexmora-api/cloudflare/src/auth.ts` | 29 |
| `secretKey` | Function | `lexmora-api/cloudflare/src/auth.ts` | 12 |
| `requireAuth` | Function | `lexmora-api/cloudflare/src/index.ts` | 89 |

## How to Explore

1. `context({name: "createToken"})` — see callers and callees
2. `query({search_query: "cluster_5"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
