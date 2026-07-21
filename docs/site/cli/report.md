# keel report

Generate reports from the session event ledger.

---

## Usage

```bash
keel report <subcommand> [flags]
```

## Subcommands

### keel report session

```bash
keel report session [session-id] [--repo .]
```

Print a summary report for the active (or named) session.

**Output includes:** session ID, duration, phases completed, total events, tool call summary, status.

---

### keel report phase

```bash
keel report phase <phase-id> [--repo .]
```

Print a report for a specific phase within the active session.

**Arguments:** Phase ID (required, e.g., `phase_1`)

**Output includes:** phase duration, tasks completed, files changed, exit criteria results.

---

### keel report tokens

```bash
keel report tokens [--repo .] [--group-by phase|implementer|actor]
```

Print a token usage report for the active session.

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--group-by` | string | | Group tokens by: `phase`, `implementer`, or `actor` |

**Output includes:** input tokens, output tokens, total tokens, grouped by the selected dimension.

---

### keel report tools

```bash
keel report tools [--repo .]
```

Print a tool usage report for the active session.

**Output includes:** tool call counts, success/failure rates, most-used tools.

---

### keel report debug

```bash
keel report debug [--repo .]
```

Print a debug-loop report for the active session.

**Output includes:** debug loop counts — how many times the agent retried failing operations.

---

## Examples

```bash
# Full session summary
keel report session

# Specific session
keel report session a1b2c3d4

# Phase-by-phase token breakdown
keel report tokens --group-by phase

# Tool usage patterns
keel report tools

# Debug loop frequency
keel report debug
```
