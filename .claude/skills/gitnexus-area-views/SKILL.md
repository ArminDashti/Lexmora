---
name: gitnexus-area-views
description: "Skill for the Views area of Lexmora. 65 symbols across 14 files."
---

# Views

65 symbols | 14 files | Cohesion: 85%

## When to Use

- Working with code in `lexmora-webui/`
- Understanding how getCredits, getSettings, updateSettings work
- Modifying views-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-webui/src/views/TransformView.vue` | loadOptions, pickDefaults, pickModeDefault, pickOperationDefault, pickTopicDefault (+17) |
| `lexmora-webui/src/views/SettingsView.vue` | load, loadCredits, persistProvider, readStoredProvider, save (+4) |
| `lexmora-webui/src/views/HistoryView.vue` | clearFilters, clearTypes, goToPage, load, toggleSort (+4) |
| `lexmora-webui/src/api/client.ts` | getCredits, getSettings, updateSettings, getHistory, getTransformOptions (+3) |
| `lexmora-webui/src/utils/instructionKey.ts` | buildInstructionKey, normalizeDirection, normalizeSlug, buildInstructionQuery |
| `lexmora-webui/src/utils/transformNotification.ts` | ensureTransformNotificationPermission, setTransformFinishedNotifyEnabled, transformNotificationSupported |
| `lexmora-webui/src/utils/textDirection.ts` | startsWithPersian, textDir |
| `lexmora-webui/src/views/UsersView.vue` | openCreate, resetForm |
| `lexmora-webui/src/components/MarkdownPreview.vue` | dir |
| `lexmora-webui/src/components/HistoryModal.vue` | localDate |

## Entry Points

Start here when exploring this area:

- **`getCredits`** (Function) — `lexmora-webui/src/api/client.ts:261`
- **`getSettings`** (Function) — `lexmora-webui/src/api/client.ts:247`
- **`updateSettings`** (Function) — `lexmora-webui/src/api/client.ts:249`
- **`load`** (Function) — `lexmora-webui/src/views/SettingsView.vue:173`
- **`loadCredits`** (Function) — `lexmora-webui/src/views/SettingsView.vue:206`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `getCredits` | Function | `lexmora-webui/src/api/client.ts` | 261 |
| `getSettings` | Function | `lexmora-webui/src/api/client.ts` | 247 |
| `updateSettings` | Function | `lexmora-webui/src/api/client.ts` | 249 |
| `load` | Function | `lexmora-webui/src/views/SettingsView.vue` | 173 |
| `loadCredits` | Function | `lexmora-webui/src/views/SettingsView.vue` | 206 |
| `persistProvider` | Function | `lexmora-webui/src/views/SettingsView.vue` | 157 |
| `readStoredProvider` | Function | `lexmora-webui/src/views/SettingsView.vue` | 152 |
| `save` | Function | `lexmora-webui/src/views/SettingsView.vue` | 267 |
| `getHistory` | Function | `lexmora-webui/src/api/client.ts` | 185 |
| `clearFilters` | Function | `lexmora-webui/src/views/HistoryView.vue` | 190 |
| `clearTypes` | Function | `lexmora-webui/src/views/HistoryView.vue` | 109 |
| `goToPage` | Function | `lexmora-webui/src/views/HistoryView.vue` | 197 |
| `load` | Function | `lexmora-webui/src/views/HistoryView.vue` | 76 |
| `toggleSort` | Function | `lexmora-webui/src/views/HistoryView.vue` | 121 |
| `toggleType` | Function | `lexmora-webui/src/views/HistoryView.vue` | 101 |
| `getTransformOptions` | Function | `lexmora-webui/src/api/client.ts` | 183 |
| `loadOptions` | Function | `lexmora-webui/src/views/TransformView.vue` | 230 |
| `pickDefaults` | Function | `lexmora-webui/src/views/TransformView.vue` | 140 |
| `pickModeDefault` | Function | `lexmora-webui/src/views/TransformView.vue` | 126 |
| `pickOperationDefault` | Function | `lexmora-webui/src/views/TransformView.vue` | 136 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `GoToPage → WithBase` | cross_community | 6 |
| `GoToPage → FormatNumber` | cross_community | 6 |
| `Remove → WithBase` | cross_community | 6 |
| `Remove → FormatNumber` | cross_community | 6 |
| `RemoveChecked → WithBase` | cross_community | 6 |
| `RemoveChecked → FormatNumber` | cross_community | 6 |
| `Save → WithBase` | cross_community | 6 |
| `Save → FormatNumber` | cross_community | 6 |
| `GoToPage → ClearAuth` | cross_community | 5 |
| `GoToPage → GetToken` | cross_community | 5 |

## How to Explore

1. `context({name: "getCredits"})` — see callers and callees
2. `query({search_query: "views"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
