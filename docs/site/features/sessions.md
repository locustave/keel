# Session Tracking

Sessions group related phase executions into a single tracked unit. They capture events, token usage, tool calls, and phase transitions, giving you a complete picture of what happened during a build.

---

## What Is a Session?

A session represents a continuous period of work on your project. When you start building phases, a session tracks everything that happens: which phases were started, which tools were called, how many tokens were used, and what the outcomes were.

Sessions are stored under `.agent/sessions/<session-id>/`.

---

## Session Lifecycle

### Starting a Session

```bash
keel session start \
  --implementer claude-code \
  --implementer-type agent
```

This creates a new session directory with:
- `session.json` — session metadata (ID, start time, identity)
- `events.jsonl` — append-only event ledger
- `state.json` — derived state (computed from events)
- `metrics.json` — aggregated metrics

Identity is auto-detected from git config if `--name` and `--email` are not provided.

Sessions are also started automatically by `keel phase start` if no active session exists.

### Checking the Active Session

```bash
keel session current
# Output: a1b2c3d4-e5f6-7890-abcd-ef1234567890
```

The active session pointer is stored at `.agent/keel/current-session`.

### Listing All Sessions

```bash
keel session list
# Output:
# * a1b2c3d4  2026-07-20T14:00:00Z  active
#   x9y8z7w6  2026-07-19T10:00:00Z  completed
```

The active session is marked with `*`.

### Ending a Session

```bash
# End the active session
keel session end

# End a specific session
keel session end a1b2c3d4-e5f6-7890-abcd-ef1234567890
```

Sessions also auto-close when all manifest phases have passed gates.

---

## Events

Events are appended to `.agent/sessions/<id>/events.jsonl` as things happen. Each event has:

```json
{
  "type": "phase_started",
  "timestamp": "2026-07-20T14:00:00Z",
  "phase_id": "phase_1",
  "actor": {
    "type": "agent",
    "name": "claude-code"
  },
  "metadata": {}
}
```

### Event Types

| Event | Emitted By | Description |
|-------|-----------|-------------|
| `phase_started` | `keel phase start` | Phase execution begins |
| `phase_completed` | `keel phase close` | Phase completed successfully |
| `phase_failed` | `keel phase failed` | Phase failed exit criteria |
| `tool_call_started` | Pre-tool hook | Before a tool invocation |
| `tool_call_completed` | Post-tool hook | After tool execution |
| `policy_evaluated` | Policy engine | Policy verdict recorded |
| `rollback_executed` | `keel rollback --confirm` | Rollback completed |
| `preflight_completed` | Preflight hook | Context capture |

### Appending Custom Events

```bash
keel event append \
  --type tool_call_completed \
  --actor-type tool \
  --actor-name "Bash" \
  --phase-id phase_2 \
  --tool-name Bash \
  --metadata '{"command":"go test ./...","exit_code":0}' \
  --token-usage '{"input_tokens":100,"output_tokens":50,"total_tokens":150}'
```

---

## Session Reports

### Full Session Summary

```bash
keel report session
```

Shows: session ID, duration, phases completed, total events, tool call summary.

```bash
# Report for a specific session
keel report session a1b2c3d4
```

### Phase Report

```bash
keel report phase phase_2
```

Shows: phase duration, tasks completed, files changed, exit criteria results.

### Token Usage Report

```bash
keel report tokens

# Group by phase, implementer, or actor
keel report tokens --group-by phase
keel report tokens --group-by implementer
```

Shows: input tokens, output tokens, total tokens, broken down by the selected grouping.

### Tool Usage Report

```bash
keel report tools
```

Shows: tool call counts, success/failure rates, most-used tools.

### Debug Loop Report

```bash
keel report debug
```

Shows: debug loop counts — how many times the agent retried failing operations.

---

## Session Directory Structure

```
.agent/sessions/<session-id>/
├── session.json          # Session metadata
├── events.jsonl          # Append-only event ledger
├── state.json            # Derived state
├── metrics.json          # Aggregated metrics
├── artifacts/
│   └── phase_N_gate.json # Copy of gate records
└── phases/
    └── phase_N/
        ├── start.json    # Phase start metadata
        ├── gate.json     # Gate record
        └── events.jsonl  # Phase-filtered events
```

---

## Hooks

Sessions integrate with hooks installed by `keel init`:

| Hook | File | Purpose |
|------|------|---------|
| Pre-tool | `.agent/hooks/pre-tool` | Policy evaluation before tool calls |
| Post-tool | `.agent/hooks/post-tool` | Event tracking after tool calls |
| Stop | `.agent/hooks/stop` | Session end on agent exit |

These hooks are registered in `.claude/settings.json` and `.codex/setup.sh` during `keel init`.

---

## Configuration

Session tracking is configured in `.agent/keel/config.yaml`. See [Configuration](../configuration.md) for all options.

To disable tracking:

```bash
keel init --tracking off
```

Or edit `.agent/keel/config.yaml` and set `tracking.mode: "off"`.
