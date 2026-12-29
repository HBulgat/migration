---
name: migration
description: Operate the Migration API traffic-migration platform via the `migration` CLI, or integrate the Go/Java Migration SDK into a service. Use when configuring `migration-server`, managing migration tasks/stages (1-7), grayscale rules, diff rules, diff records/statistics, alert rules/templates, or wiring Go/Java SDK code.
---

# Migration Platform Skill

Operate the Migration platform through the `migration` CLI, and integrate Go or Java services with the Migration SDK.

- **Integrating Go or Java SDK into a service** → read [`sdk-integration.md`](sdk-integration.md)

## 1. Setup & Authentication

Verify the CLI binary and session before running operational commands:

```bash
migration version
migration config --list
migration whoami --json
```

If not configured or unauthorized:

```bash
# Point to migration-server (git config style; saved in ~/.migration/config.json)
migration config url=http://127.0.0.1:8080

# Authenticate and persist JWT locally
migration login -u admin -p <password> --json
```

Resolution precedence: `--server` / `--token` flags > `MIGRATION_SERVER_URL` / `MIGRATION_TOKEN` env > `~/.migration/config.json`. Always pass `--json` when parsing output programmatically.

## 2. Progressive 7-Stage Cutover Workflow

| Stage | Name | Primary Return | Async Shadow + Diff |
|---|---|---|---|
| `1` | `OLD` | Old | No |
| `2` | `VALIDATION_GRAY` | Old | Gray hit only |
| `3` | `VALIDATION_ALL` | Old | All traffic |
| `4` | `GO_LIVE_GRAY` | New (gray hit) / Old (miss) | Gray miss only |
| `5` | `GO_LIVE_ALL` | New | All traffic (old async) |
| `6` | `DECOMMISSIONING_GRAY` | New | Gray miss only |
| `7` | `DECOMMISSIONING_ALL` | New | No |

### Safe Cutover Loop (follow in order)

1. **Inspect current state & metrics** before changing traffic:
   ```bash
   migration task get <key> --json
   migration record stats <key> --json
   ```
2. **Investigate diffs** when `diff_count > 0`:
   ```bash
   migration record list --key <key> --has-diff true --page-size 10 --json
   migration record detail <record_id> --json
   ```
3. **Eliminate noise or fix bugs**:
   - Real bug in new API → fix code and re-verify before advancing stage.
   - Expected non-functional difference (timestamps, float rounding, unordered array) → add a diff rule:
     ```bash
     # IGNORE / TOLERANCE / SORT / SCRIPT (CEL)
     migration diff-rule create <key> --type IGNORE --path '$.timestamp' --json
     migration diff-rule create <key> --type TOLERANCE --path '$.unitCost' --value '0.01' --json
     migration diff-rule create <key> --type SORT --path '$.warehouses' --value 'warehouseCode' --json
     migration diff-rule create <key> --type SCRIPT --path '$.price' --value 'double(newValue) - double(oldValue) <= 0.01' --json
     ```
     CEL variables: `oldValue`, `newValue`, `fieldPath`, `diffType` (`ADD`/`REMOVE`/`MODIFY`). Expression returning `true` ignores the diff.
4. **Configure grayscale rules** (required for stages `2`, `4`, `6`):
   ```bash
   migration gray create <key> --type PERCENTAGE --value 20 --json
   migration gray create <key> --type WHITELIST --value '["u_vip_1","u_vip_2"]' --json
   migration gray create <key> --type BLACKLIST --value '["u_blocked"]' --json
   migration gray create <key> --type EXPRESSION --value "region == 'cn-east'" --json
   ```
5. **Advance stage** only after confirming target diff consistency:
   ```bash
   migration task status <key> <1-7> --json
   ```
   To roll back immediately on regression, switch back to stage `1` (`OLD`) or `3` (`VALIDATION_ALL`).

## 3. Command Quick Reference

Run `migration <group> --help` for full flags. Groups:

- **Config & Auth**: `config [url[=val] | --list | --unset <key>]`, `login`, `logout`, `whoami`, `version`
- **Tasks**: `task list [--all | --key <kw>]`, `task get <key>`, `task create <key> --status <1-7> --desc <text>`, `task update <key>`, `task status <key> <1-7>`, `task delete <key>`
- **Gray Rules**: `gray list <key>`, `gray create <key> --type <T> --value <V>`, `gray update <key> <id>`, `gray enable <key> <id> <true|false>`, `gray delete <key> <id>`
- **Diff Rules**: `diff-rule list <key>`, `diff-rule create <key> --type <T> --path <P> [--value <V>] [--weight <N>]`, `diff-rule update <key> <id>`, `diff-rule enable <key> <id> <true|false>`, `diff-rule delete <key> <id>`
- **Diff Records**: `record list [--key <k>] [--trace-id <t>] [--has-diff true|false]`, `record detail <id>`, `record stats [key] [--start <RFC3339>] [--end <RFC3339>]`
- **Alerts**: `alert-rule list|create|update|enable|delete`, `alert-tpl list|create|update`
