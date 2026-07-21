# Audit Trail

Every phase produces audit artifacts. These give you a complete, immutable record of what happened — who built it, what model was used, what commands ran, what files changed, and whether exit criteria passed.

---

## Audit Artifacts

### Build Ledger (`docs/build-ledger/phase_N_build.md`)

Human-readable summary of what was built in a phase. Written by `keel phase close`.

Contains:
- Phase number and name
- Agent and model used
- Summary of what was built
- Files changed
- Commands run
- Exit criteria results
- Timestamp

### Audit Log (`docs/audit/phase_N.log`)

Timestamped, human-readable log of actions taken during the phase. Written by `keel phase close`.

### Audit Event Log (`.agent/audit.jsonl`)

Append-only, machine-readable event log. One JSON line per major event. Never deleted — even rollback only appends new events.

```json
{"event_type":"phase.passed","timestamp_utc":"2026-07-20T14:12:00Z","phase":1,"agent":"claude","model":"opus"}
{"event_type":"phase.passed","timestamp_utc":"2026-07-20T14:28:00Z","phase":2,"agent":"claude","model":"opus"}
{"event_type":"rollback.executed","timestamp_utc":"2026-07-20T15:00:00Z","metadata":{"phases_unwound":[3,2]}}
```

### Run Log (`.agent/run_log.jsonl`)

Append-only execution log. Similar to audit.jsonl but focused on execution metadata.

### Session Events (`.agent/sessions/<id>/events.jsonl`)

Per-session event ledger with tool calls, token usage, and phase transitions. See [Session Tracking](sessions.md).

---

## What Survives Rollback

Rollback deletes created files and restores modified files, but it **never** deletes:

| Artifact | Why it survives |
|----------|----------------|
| `docs/audit/phase_N.log` | Audit trail is immutable |
| `docs/build-ledger/phase_N_build.md` | Build record is immutable |
| `docs/decisions/*.md` | ADRs are permanent records |
| `.agent/audit.jsonl` | Append-only — rollback adds an event, never removes |
| Failed gate files | Preserved for audit |
| Rolled-back gate files | Renamed to `.rolled_back.json`, not deleted |

---

## Verification

`keel verify` checks that passed gates have corresponding audit artifacts:

```bash
keel verify
# Errors if:
# - phase 2 gate is passed but build ledger is missing
# - phase 2 gate is passed but audit log is missing
# - phase 2 passed gate has failing exit criteria in exit_criteria_results
```

---

## Gate Records

Gate records at `.agent/phase_gates/phase_N.gate.json` are the canonical source of truth. They contain:

```json
{
  "phase": 2,
  "name": "Core API",
  "status": "passed",
  "timestamp_utc": "2026-07-20T14:28:00Z",
  "agent": "claude",
  "model": "opus",
  "summary": "Implemented POST /api/v1/shorten and GET /:code",
  "git_sha_before": "abc1234",
  "git_sha_after": "def5678",
  "files_changed": ["internal/api/handler.go", "internal/api/handler_test.go"],
  "commands": ["go test ./internal/api/..."],
  "exit_criteria_results": [
    {"criterion": "go test exits 0", "passed": true},
    {"criterion": "curl POST returns 201", "passed": true}
  ]
}
```

---

## Querying the Audit Trail

### Session Reports

```bash
# Full session summary
keel report session

# Specific phase
keel report phase phase_2

# Token usage
keel report tokens --group-by phase

# Tool usage
keel report tools

# Debug loops
keel report debug
```

### Manual Inspection

```bash
# Read the build ledger
cat docs/build-ledger/phase_2_build.md

# Read the audit log
cat docs/audit/phase_2.log

# Query audit events
cat .agent/audit.jsonl | jq '.event_type'

# Read a gate file
cat .agent/phase_gates/phase_2.gate.json | jq .
```
