# keel phase

Emit phase lifecycle events to the active session ledger.

---

## Subcommands

### keel phase start

```bash
keel phase start <N> [--repo .]
```

Start phase N. Creates pre-phase snapshot and runbook.

**What it does:**
- Captures pre-phase file manifest (`.agent/snapshots/phase_N.pre.manifest.json`)
- Saves current git SHA (`.agent/snapshots/phase_N.pre.sha`)
- Generates operational runbook (`.agent/runbooks/phase_N_runbook.md`)
- Emits `phase_started` session event
- Starts a session automatically if none is active

**Arguments:** Phase number (required, non-negative integer)

---

### keel phase complete

```bash
keel phase complete <N> [--repo .]
```

Emit a `phase_completed` event. This is a lightweight marker. For the full artifact write, use `keel phase close`.

**Arguments:** Phase number (required)

---

### keel phase failed

```bash
keel phase failed <N> [--repo .] [--reason "explanation"]
```

Emit a `phase_failed` event with an optional reason. The phase can be retried after fixing the issue.

**Arguments:** Phase number (required)

**Flags:**
| Flag | Type | Description |
|------|------|-------------|
| `--reason` | string | Reason for failure (optional) |

---

### keel phase close

```bash
keel phase close <N> \
  --agent <agent-name> \
  --model <model-name> \
  --summary "<what was built>" \
  --criteria-json '[{"criterion":"...","passed":true}]' \
  [--repo .] \
  [--git-sha-before <sha>] \
  [--git-sha-after <sha>]
```

Close a phase and write all required artifacts. **This is the most important command in Keel.** A phase is not complete until this runs.

**Arguments:** Phase number (required)

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--agent` | string | | Agent identifier (e.g., `claude`) |
| `--model` | string | | Model used (e.g., `opus`) |
| `--summary` | string | | Brief summary of what was built |
| `--criteria-json` | string | | Exit criteria as JSON array |
| `--git-sha-before` | string | auto-detected | Git SHA before phase started |
| `--git-sha-after` | string | auto-detected | Git SHA after phase completed |

**What it writes:**

| Artifact | Location |
|----------|----------|
| Gate record | `.agent/phase_gates/phase_N.gate.json` |
| Rollback DAG | `.agent/snapshots/phase_N.rollback.json` |
| Build ledger | `docs/build-ledger/phase_N_build.md` |
| Audit log | `docs/audit/phase_N.log` |
| Audit event | `.agent/audit.jsonl` (appended) |
| Run log event | `.agent/run_log.jsonl` (appended) |
| Session event | `.agent/sessions/<id>/events.jsonl` (appended) |
| File stash | `.agent/snapshots/stash_N/` (modified files only) |

If all manifest phases have passed gates after closing, the session auto-closes.

**Example:**

```bash
keel phase close 2 \
  --agent claude \
  --model opus \
  --summary "Implemented POST /api/v1/shorten and GET /:code redirect" \
  --criteria-json '[
    {"criterion":"go test ./internal/api/... exits 0","passed":true},
    {"criterion":"curl POST returns 201","passed":true},
    {"criterion":"curl GET /:code returns 302","passed":true}
  ]'
```
