---
name: gitnexus-area-api
description: "Skill for the Api area of Lexmora. 52 symbols across 9 files."
---

# Api

52 symbols | 9 files | Cohesion: 75%

## When to Use

- Working with code in `lexmora-webui/`
- Understanding how clearData, createInstruction, createQuiz work
- Modifying api-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-webui/src/api/client.ts` | clearData, createInstruction, createQuiz, getAuthProviders, getHistoryItem (+29) |
| `lexmora-webui/src/views/SettingsView.vue` | clearAll, logout, createApiKey, loadApiKeys, revokeApiKey (+1) |
| `lexmora-webui/src/views/UsersView.vue` | openLoginHistory, closeForm, submitForm, load, toggleActive |
| `lexmora-webui/src/views/InstructionsView.vue` | load, save |
| `lexmora-webui/src/components/HistoryFeedback.vue` | react |
| `lexmora-webui/src/views/QuizView.vue` | startQuiz |
| `lexmora-webui/src/views/LoginView.vue` | submit |
| `lexmora-webui/src/views/RegisterView.vue` | submit |
| `lexmora-webui/src/components/AppLayout.vue` | links |

## Entry Points

Start here when exploring this area:

- **`clearData`** (Function) — `lexmora-webui/src/api/client.ts:263`
- **`createInstruction`** (Function) — `lexmora-webui/src/api/client.ts:235`
- **`createQuiz`** (Function) — `lexmora-webui/src/api/client.ts:212`
- **`getAuthProviders`** (Function) — `lexmora-webui/src/api/client.ts:134`
- **`getHistoryItem`** (Function) — `lexmora-webui/src/api/client.ts:218`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `clearData` | Function | `lexmora-webui/src/api/client.ts` | 263 |
| `createInstruction` | Function | `lexmora-webui/src/api/client.ts` | 235 |
| `createQuiz` | Function | `lexmora-webui/src/api/client.ts` | 212 |
| `getAuthProviders` | Function | `lexmora-webui/src/api/client.ts` | 134 |
| `getHistoryItem` | Function | `lexmora-webui/src/api/client.ts` | 218 |
| `getInstruction` | Function | `lexmora-webui/src/api/client.ts` | 233 |
| `getInstructions` | Function | `lexmora-webui/src/api/client.ts` | 231 |
| `getStats` | Function | `lexmora-webui/src/api/client.ts` | 229 |
| `listUserLoginHistory` | Function | `lexmora-webui/src/api/client.ts` | 163 |
| `setReaction` | Function | `lexmora-webui/src/api/client.ts` | 223 |
| `updateInstruction` | Function | `lexmora-webui/src/api/client.ts` | 241 |
| `clearAuth` | Function | `lexmora-webui/src/api/client.ts` | 34 |
| `getToken` | Function | `lexmora-webui/src/api/client.ts` | 20 |
| `isAuthenticated` | Function | `lexmora-webui/src/api/client.ts` | 68 |
| `oauthStartUrl` | Function | `lexmora-webui/src/api/client.ts` | 86 |
| `react` | Function | `lexmora-webui/src/components/HistoryFeedback.vue` | 22 |
| `load` | Function | `lexmora-webui/src/views/InstructionsView.vue` | 37 |
| `save` | Function | `lexmora-webui/src/views/InstructionsView.vue` | 58 |
| `startQuiz` | Function | `lexmora-webui/src/views/QuizView.vue` | 24 |
| `clearAll` | Function | `lexmora-webui/src/views/SettingsView.vue` | 298 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `GoToPage → WithBase` | cross_community | 6 |
| `GoToPage → FormatNumber` | cross_community | 6 |
| `Remove → WithBase` | cross_community | 6 |
| `Remove → FormatNumber` | cross_community | 6 |
| `RemoveChecked → WithBase` | cross_community | 6 |
| `RemoveChecked → FormatNumber` | cross_community | 6 |
| `RevokeApiKey → WithBase` | cross_community | 6 |
| `RevokeApiKey → FormatNumber` | cross_community | 6 |
| `Save → WithBase` | cross_community | 6 |
| `Save → FormatNumber` | cross_community | 6 |

## How to Explore

1. `context({name: "clearData"})` — see callers and callees
2. `query({search_query: "api"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
