---
name: gitnexus-area-cluster-13
description: "Skill for the Cluster_13 area of Lexmora. 8 symbols across 1 files."
---

# Cluster_13

8 symbols | 1 files | Cohesion: 100%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how getTransformOptions work
- Modifying cluster_13-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/transform.ts` | buildDirectionOptions, directionLabel, ensureMode, getTransformOptions, sortedLanguageOptions (+3) |

## Entry Points

Start here when exploring this area:

- **`getTransformOptions`** (Function) — `lexmora-api/cloudflare/src/transform.ts:302`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `getTransformOptions` | Function | `lexmora-api/cloudflare/src/transform.ts` | 302 |
| `buildDirectionOptions` | Function | `lexmora-api/cloudflare/src/transform.ts` | 274 |
| `directionLabel` | Function | `lexmora-api/cloudflare/src/transform.ts` | 50 |
| `ensureMode` | Function | `lexmora-api/cloudflare/src/transform.ts` | 290 |
| `sortedLanguageOptions` | Function | `lexmora-api/cloudflare/src/transform.ts` | 250 |
| `sortedOptions` | Function | `lexmora-api/cloudflare/src/transform.ts` | 246 |
| `splitOpDirMode` | Function | `lexmora-api/cloudflare/src/transform.ts` | 257 |
| `titleFromSlug` | Function | `lexmora-api/cloudflare/src/transform.ts` | 65 |

## How to Explore

1. `context({name: "getTransformOptions"})` — see callers and callees
2. `query({search_query: "cluster_13"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
