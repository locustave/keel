# keel rollback

Roll back a phase and all downstream phases.

---

## Usage

```bash
# Dry-run (default)
keel rollback <phase> [--repo .]

# Execute rollback
keel rollback <phase> --confirm [--repo .]

# Write a rollback DAG from a gate file
keel rollback write-dag --phase <N> [--repo .]
```

## Subcommands

### keel rollback \<phase\>

Roll back a build phase and all downstream phases.

**Arguments:** Phase number (required, non-negative integer)

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--confirm` | bool | `false` | Execute the rollback (default: dry-run) |
| `--repo` | string | `.` | Path to the target repository |

**Dry-run output:**

```
Rollback plan — 2 phase(s) will be unwound:

  Phase 4: Dashboard and Delete
    Created files (4): internal/dashboard/handler.go, ...
    Modified files (2): go.mod, go.sum
    Gate -> phase_4.rolled_back.json

  Phase 3: Click Tracking
    Created files (3): internal/api/click.go, ...
    Gate -> phase_3.rolled_back.json

Dry run. Run with --confirm to execute.
```

**With `--confirm`:**
1. Processes phases in reverse order (highest first)
2. Deletes files created by each phase
3. Restores modified files from stash
4. Renames gate files to `.rolled_back.json`
5. Appends rollback event to `.agent/audit.jsonl`

**What is preserved:** Audit logs, build ledgers, ADRs, failed gates, the audit event log.

### keel rollback write-dag

Derive and write a rollback DAG from a passed gate file.

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--phase` | int | required | Phase number (must be >= 0) |
| `--repo` | string | `.` | Path to the target repository |

**Output:** `.agent/snapshots/phase_N.rollback.json`

## Examples

```bash
# See what would happen
keel rollback 3

# Execute the rollback
keel rollback 3 --confirm

# Regenerate a rollback DAG
keel rollback write-dag --phase 2
```

See [Snapshots and Rollback](../features/snapshots.md) for more details.
