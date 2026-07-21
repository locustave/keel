# Phase System

The phase system is the core of Keel. It breaks your project build into ordered, scoped units of work. Each phase has defined inputs, tasks, exit criteria, and produces structured artifacts when closed.

---

## What Is a Phase?

A phase is a single unit of work in your build plan. Phase 0 is always planning (generating the TDD and manifest). Subsequent phases implement your product.

Each phase has:
- **A number** — zero-indexed, contiguous (0, 1, 2, ...)
- **A goal** — what this phase accomplishes
- **Allowed paths** — which files the agent can touch
- **Tasks** — what to implement
- **Exit criteria** — what must pass before closing
- **Out of scope** — what this phase explicitly does not include

---

## The Build Manifest

`BUILD_MANIFEST.yaml` is the ordered plan for your entire project. It lists every phase with its tasks and exit criteria.

```yaml
phases:
  - phase: 0
    name: Controlled Execution Harness Bootstrap
    goal: Generate TDD, manifest, and phase files
    tasks:
      - Generate TDD from PRD
    exit_criteria:
      - bash scripts/verify_phase0.sh exits 0

  - phase: 1
    name: Database Schema
    goal: Create schema and migrations
    tasks:
      - Write migration SQL
      - Configure Docker Compose
    exit_criteria:
      - docker compose up -d exits 0
```

### Generating the Manifest

The manifest is generated during Phase 0 by the agent, or manually:

```bash
# Dry-run: show what would be generated
keel plan-phases --tdd docs/TDD.md

# Write the manifest
keel plan-phases --tdd docs/TDD.md --confirm
```

### Manifest Rules

- Phase numbers must be contiguous starting from 0
- `keel verify` checks contiguity
- The manifest is not modified during product phases — only during Phase 0 or feature approval

---

## Phase Build Files

Each phase has a detailed build file at `docs/phases/phase_N.md`. This is what the agent reads when you run `/keel-run N`.

### Required Sections

| Section | Purpose |
|---------|---------|
| `## Phase Goal` or `## Phase Summary` | What the phase accomplishes |
| `## Allowed Paths` | Files the agent may create or modify |
| `## Blocked Paths` | Files the agent must not touch |
| `## Manifest Tasks` or `## Tasks` | Tasks to implement |
| `## Verification Commands` | Commands to run for verification |
| `## Exit Criteria` | Conditions that must be true to close |
| `## Out of Scope` | Explicit boundary declarations |

`keel verify` checks that every phase file contains these sections.

### Allowed vs Blocked Paths

Paths in the **Allowed Paths** section define the agent's sandbox for that phase:

```markdown
## Allowed Paths

- `internal/api/`
- `internal/db/`
- `docker-compose.yml`
- `go.mod`
- `go.sum`

## Blocked Paths

- `docs/PRD.md`
- `docs/TDD.md`
- `BUILD_MANIFEST.yaml`
- `docs/phases/`
- `keel/`
```

`keel verify` checks that allowed and blocked paths do not overlap.

---

## Phase Lifecycle Commands

### Start a Phase

```bash
keel phase start <N>
```

What it does:
- Captures a pre-phase file manifest (checksums of all files)
- Saves the current git SHA for rollback
- Generates an operational runbook at `.agent/runbooks/phase_N_runbook.md`
- Emits a `phase_started` session event

### Mark Phase Complete

```bash
keel phase complete <N>
```

Emits a `phase_completed` session event. This is a lightweight marker — use `keel phase close` for the full artifact write.

### Mark Phase Failed

```bash
keel phase failed <N> [--reason "explanation"]
```

Emits a `phase_failed` session event with an optional reason. The phase can be retried.

### Close a Phase (Critical)

```bash
keel phase close <N> \
  --agent claude \
  --model opus \
  --summary "Brief description of what was built" \
  --criteria-json '[{"criterion":"go test exits 0","passed":true}]'
```

This is the most important command. It writes all required artifacts in one step:

| Artifact | Location | Format |
|----------|----------|--------|
| Gate record | `.agent/phase_gates/phase_N.gate.json` | JSON |
| Rollback DAG | `.agent/snapshots/phase_N.rollback.json` | JSON |
| Build ledger | `docs/build-ledger/phase_N_build.md` | Markdown |
| Audit log | `docs/audit/phase_N.log` | Text |
| Audit event | `.agent/audit.jsonl` | JSONL (appended) |
| Run log | `.agent/run_log.jsonl` | JSONL (appended) |
| Session event | `.agent/sessions/<id>/events.jsonl` | JSONL (appended) |

**A phase is not complete until `keel phase close` has been run.** Without it, there is no gate record, no rollback capability, and `keel current-phase` will not recognize the phase as done.

---

## Gate Records

Gate records are the source of truth for phase state. They live at `.agent/phase_gates/phase_N.gate.json`.

### Structure

```json
{
  "phase": 1,
  "name": "Database Schema",
  "status": "passed",
  "timestamp_utc": "2026-07-20T14:12:00Z",
  "agent": "claude",
  "model": "opus",
  "summary": "Created PostgreSQL schema with urls table",
  "git_sha_before": "abc1234",
  "git_sha_after": "def5678",
  "files_changed": [
    "docker-compose.yml",
    "migrations/001_create_urls.sql",
    "internal/db/db.go"
  ],
  "commands": [
    "docker compose up -d",
    "go test ./internal/db/..."
  ],
  "exit_criteria_results": [
    {"criterion": "docker compose up -d exits 0", "passed": true},
    {"criterion": "migration applies cleanly", "passed": true}
  ]
}
```

### Gate States

| Status | Meaning |
|--------|---------|
| `passed` | Phase completed successfully |
| `failed` | Phase failed exit criteria |
| `pending` | Phase has not been attempted |

Rolled-back gates are renamed to `phase_N.rolled_back.json` (preserved for audit).

---

## Checking Phase State

```bash
# What phase is next?
keel current-phase

# Output:
# Passed phases : [0, 1, 2]
# Next phase    : 3
# STATUS: in-progress
```

`keel current-phase` also warns if a phase was started but never closed:

```
WARNING: Phase 3 was started (has pre-manifest) but never closed.
Run: keel phase close 3
```

---

## Phase Verification

```bash
keel verify
```

Checks:
- All required harness files exist
- Manifest phases are contiguous (0, 1, 2, ...)
- Every phase has a `docs/phases/phase_N.md` file
- Phase files contain all required sections
- Allowed and blocked paths do not overlap
- Passed gates have build ledgers and audit logs
- Passed gates have valid exit criteria results
- No orphaned phases (started but never closed)
- No stale references to retired files

```bash
# Also verify a specific phase gate
keel verify --phase 3
```
