---
name: gitnexus-area-i18n
description: "Skill for the I18n area of Lexmora. 7 symbols across 3 files."
---

# I18n

7 symbols | 3 files | Cohesion: 74%

## When to Use

- Working with code in `lexmora-webui/`
- Understanding how t, copyResult, pasteInto work
- Modifying i18n-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-webui/src/i18n/index.ts` | formatNumber, t, applyLocaleAttributes, setLocale |
| `lexmora-webui/src/views/TransformView.vue` | copyResult, pasteInto |
| `lexmora-webui/src/components/LanguageSelect.vue` | onChange |

## Entry Points

Start here when exploring this area:

- **`t`** (Function) — `lexmora-webui/src/i18n/index.ts:650`
- **`copyResult`** (Function) — `lexmora-webui/src/views/TransformView.vue:259`
- **`pasteInto`** (Function) — `lexmora-webui/src/views/TransformView.vue:243`
- **`onChange`** (Function) — `lexmora-webui/src/components/LanguageSelect.vue:6`
- **`setLocale`** (Function) — `lexmora-webui/src/i18n/index.ts:631`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `t` | Function | `lexmora-webui/src/i18n/index.ts` | 650 |
| `copyResult` | Function | `lexmora-webui/src/views/TransformView.vue` | 259 |
| `pasteInto` | Function | `lexmora-webui/src/views/TransformView.vue` | 243 |
| `onChange` | Function | `lexmora-webui/src/components/LanguageSelect.vue` | 6 |
| `setLocale` | Function | `lexmora-webui/src/i18n/index.ts` | 631 |
| `formatNumber` | Function | `lexmora-webui/src/i18n/index.ts` | 645 |
| `applyLocaleAttributes` | Function | `lexmora-webui/src/i18n/index.ts` | 625 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `GoToPage → FormatNumber` | cross_community | 6 |
| `Remove → FormatNumber` | cross_community | 6 |
| `RemoveChecked → FormatNumber` | cross_community | 6 |
| `RevokeApiKey → FormatNumber` | cross_community | 6 |
| `Save → FormatNumber` | cross_community | 6 |
| `ToggleActive → FormatNumber` | cross_community | 6 |
| `React → FormatNumber` | cross_community | 5 |
| `Load → FormatNumber` | cross_community | 5 |
| `LoadOptions → FormatNumber` | cross_community | 5 |
| `Submit → FormatNumber` | cross_community | 5 |

## How to Explore

1. `context({name: "t"})` — see callers and callees
2. `query({search_query: "i18n"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
