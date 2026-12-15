---
name: gitnexus-area-cluster-14
description: "Skill for the Cluster_14 area of Lexmora. 6 symbols across 1 files."
---

# Cluster_14

6 symbols | 1 files | Cohesion: 94%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how buildInstructionKey work
- Modifying cluster_14-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/src/transform.ts` | buildInstructionKey, normalizeDirection, normalizeSlug, requireInstruction, resolveTransform (+1) |

## Entry Points

Start here when exploring this area:

- **`buildInstructionKey`** (Function) — `lexmora-api/cloudflare/src/transform.ts:353`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `buildInstructionKey` | Function | `lexmora-api/cloudflare/src/transform.ts` | 353 |
| `normalizeDirection` | Function | `lexmora-api/cloudflare/src/transform.ts` | 31 |
| `normalizeSlug` | Function | `lexmora-api/cloudflare/src/transform.ts` | 25 |
| `requireInstruction` | Function | `lexmora-api/cloudflare/src/transform.ts` | 80 |
| `resolveTransform` | Function | `lexmora-api/cloudflare/src/transform.ts` | 85 |
| `translateInstructionKey` | Function | `lexmora-api/cloudflare/src/transform.ts` | 72 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `BuildInstructionKey → NormalizeSlug` | intra_community | 3 |
| `ResolveTransform → NormalizeSlug` | intra_community | 3 |

## How to Explore

1. `context({name: "buildInstructionKey"})` — see callers and callees
2. `query({search_query: "cluster_14"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
