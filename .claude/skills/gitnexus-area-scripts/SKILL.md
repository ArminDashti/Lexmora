---
name: gitnexus-area-scripts
description: "Skill for the Scripts area of Lexmora. 20 symbols across 7 files."
---

# Scripts

20 symbols | 7 files | Cohesion: 100%

## When to Use

- Working with code in `lexmora-api/`
- Understanding how emit_history, emit_instructions, emit_settings work
- Modifying scripts-related functionality

## Key Files

| File | Symbols |
|------|---------|
| `lexmora-api/cloudflare/scripts/pg_to_d1.py` | emit_history, emit_instructions, emit_settings, emit_users, esc (+1) |
| `lexmora-api/cloudflare/scripts/deploy_via_api.py` | cf, deploy, token |
| `lexmora-api/cloudflare/scripts/t3_export_json.py` | main, run, ssh |
| `lexmora-api/cloudflare/scripts/make_batch_mcp.py` | main, make_batch_code |
| `lexmora-api/cloudflare/scripts/split_d1_batches.py` | main, split_statements |
| `lexmora-webui/scripts/build_assets_manifest.py` | file_hash, main |
| `lexmora-webui/scripts/upload_assets.py` | content_type_for, main |

## Entry Points

Start here when exploring this area:

- **`emit_history`** (Function) — `lexmora-api/cloudflare/scripts/pg_to_d1.py:52`
- **`emit_instructions`** (Function) — `lexmora-api/cloudflare/scripts/pg_to_d1.py:42`
- **`emit_settings`** (Function) — `lexmora-api/cloudflare/scripts/pg_to_d1.py:27`
- **`emit_users`** (Function) — `lexmora-api/cloudflare/scripts/pg_to_d1.py:17`
- **`esc`** (Function) — `lexmora-api/cloudflare/scripts/pg_to_d1.py:10`

## Key Symbols

| Symbol | Type | File | Line |
|--------|------|------|------|
| `emit_history` | Function | `lexmora-api/cloudflare/scripts/pg_to_d1.py` | 52 |
| `emit_instructions` | Function | `lexmora-api/cloudflare/scripts/pg_to_d1.py` | 42 |
| `emit_settings` | Function | `lexmora-api/cloudflare/scripts/pg_to_d1.py` | 27 |
| `emit_users` | Function | `lexmora-api/cloudflare/scripts/pg_to_d1.py` | 17 |
| `esc` | Function | `lexmora-api/cloudflare/scripts/pg_to_d1.py` | 10 |
| `main` | Function | `lexmora-api/cloudflare/scripts/pg_to_d1.py` | 67 |
| `cf` | Function | `lexmora-api/cloudflare/scripts/deploy_via_api.py` | 37 |
| `deploy` | Function | `lexmora-api/cloudflare/scripts/deploy_via_api.py` | 55 |
| `token` | Function | `lexmora-api/cloudflare/scripts/deploy_via_api.py` | 18 |
| `main` | Function | `lexmora-api/cloudflare/scripts/t3_export_json.py` | 69 |
| `run` | Function | `lexmora-api/cloudflare/scripts/t3_export_json.py` | 35 |
| `ssh` | Function | `lexmora-api/cloudflare/scripts/t3_export_json.py` | 51 |
| `main` | Function | `lexmora-api/cloudflare/scripts/make_batch_mcp.py` | 35 |
| `make_batch_code` | Function | `lexmora-api/cloudflare/scripts/make_batch_mcp.py` | 6 |
| `main` | Function | `lexmora-api/cloudflare/scripts/split_d1_batches.py` | 54 |
| `split_statements` | Function | `lexmora-api/cloudflare/scripts/split_d1_batches.py` | 14 |
| `file_hash` | Function | `lexmora-webui/scripts/build_assets_manifest.py` | 10 |
| `main` | Function | `lexmora-webui/scripts/build_assets_manifest.py` | 15 |
| `content_type_for` | Function | `lexmora-webui/scripts/upload_assets.py` | 33 |
| `main` | Function | `lexmora-webui/scripts/upload_assets.py` | 41 |

## Execution Flows

| Flow | Type | Steps |
|------|------|-------|
| `Main → Esc` | intra_community | 3 |

## How to Explore

1. `context({name: "emit_history"})` — see callers and callees
2. `query({search_query: "scripts"})` — find related execution flows
3. Read key files listed above for implementation details
4. `explain({target: "<file or symbol>"})` — persisted taint findings (source→sink data flows), when indexed with `--pdg`
