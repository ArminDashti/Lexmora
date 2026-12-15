---
name: gitnexus-area-cluster-73
description: "Skill for the Cluster_73 area of Lexmora. 4 symbols across 1 files."
---

# Cluster_73

4 symbols | 1 files | Cohesion: 55%

## When to Use

- Working with code in `lexmora-webui/`
- Understanding how isTransformFinishedNotifyEnabled, notifyTransformFinished, prepareTransformFinishedNotification work
- Modifying cluster_73-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-webui/src/utils/transformNotification.ts` | isTransformFinishedNotifyEnabled, notificationIconUrl, notifyTransformFinished, prepareTransformFinishedNotification |

## Entry Points

Start here when exploring this area:

- **`isTransformFinishedNotifyEnabled`** (Function) — `lexmora-webui/src/utils/transformNotification.ts:4`
- **`notifyTransformFinished`** (Function) — `lexmora-webui/src/utils/transformNotification.ts:31`
- **`prepareTransformFinishedNotification`** (Function) — `lexmora-webui/src/utils/transformNotification.ts:47`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `isTransformFinishedNotifyEnabled` | Function | `lexmora-webui/src/utils/transformNotification.ts` | 4 |
| `notifyTransformFinished` | Function | `lexmora-webui/src/utils/transformNotification.ts` | 31 |
| `prepareTransformFinishedNotification` | Function | `lexmora-webui/src/utils/transformNotification.ts` | 47 |
| `notificationIconUrl` | Function | `lexmora-webui/src/utils/transformNotification.ts` | 25 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `Submit → TransformNotificationSupported` | cross_community | 4 |
| `Submit → IsTransformFinishedNotifyEnabled` | cross_community | 3 |
| `Submit → NotificationIconUrl` | cross_community | 3 |

## How to Explore

1. `context({name: "isTransformFinishedNotifyEnabled"})` — see callers and callees
2. `query({search_query: "cluster_73"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
