---
name: gitnexus-area-cluster-6
description: "Skill for the Cluster_6 area of Lexmora. 5 symbols across 3 files."
---

# Cluster_6

5 symbols | 3 files | Cohesion: 100%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how ensureDefaultUser, hashPassword, ensureDefaultInstructions work
- Modifying cluster_6-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/auth.ts` | ensureDefaultUser, hashPassword |
| `lexmora-api/cloudflare/src/seed.ts` | ensureDefaultInstructions, ensureSettingsRow |
| `lexmora-api/cloudflare/src/index.ts` | bootstrap |

## Entry Points

Start here when exploring this area:

- **`ensureDefaultUser`** (Function) — `lexmora-api/cloudflare/src/auth.ts:37`
- **`hashPassword`** (Function) — `lexmora-api/cloudflare/src/auth.ts:4`
- **`ensureDefaultInstructions`** (Function) — `lexmora-api/cloudflare/src/seed.ts:32`
- **`ensureSettingsRow`** (Function) — `lexmora-api/cloudflare/src/seed.ts:26`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `ensureDefaultUser` | Function | `lexmora-api/cloudflare/src/auth.ts` | 37 |
| `hashPassword` | Function | `lexmora-api/cloudflare/src/auth.ts` | 4 |
| `ensureDefaultInstructions` | Function | `lexmora-api/cloudflare/src/seed.ts` | 32 |
| `ensureSettingsRow` | Function | `lexmora-api/cloudflare/src/seed.ts` | 26 |
| `bootstrap` | Function | `lexmora-api/cloudflare/src/index.ts` | 26 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `Bootstrap → HashPassword` | intra_community | 3 |

## How to Explore

1. `context({name: "ensureDefaultUser"})` — see callers and callees
2. `query({search_query: "cluster_6"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
