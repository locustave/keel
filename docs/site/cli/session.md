# keel session

Manage keel sessions.

---

## Usage

```bash
keel session <subcommand> [flags]
```

## Subcommands

### keel session start

```bash
keel session start [--repo .] \
  [--name "Your Name"] \
  [--email "you@example.com"] \
  [--implementer claude-code] \
  [--implementer-type agent]
```

Start a new tracking session.

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--repo` | string | `.` | Path to repository root |
| `--name` | string | auto-detected | Identity name |
| `--email` | string | auto-detected | Identity email |
| `--implementer` | string | | Implementer name (e.g., `claude-code`) |
| `--implementer-type` | string | `agent` | Type: `agent`, `human`, or `automation` |

Creates `.agent/sessions/<id>/` with session.json, events.jsonl, state.json, metrics.json.

Identity is auto-detected from git config if not provided.

---

### keel session current

```bash
keel session current [--repo .]
```

Print the active session ID.

---

### keel session list

```bash
keel session list [--repo .]
```

List all sessions (newest first). Active session marked with `*`.

---

### keel session end

```bash
keel session end [session-id] [--repo .]
```

End the active session (or a specific session by ID). Marks the session as completed and writes the end timestamp.

**Arguments:** Session ID (optional — ends active session if omitted)

---

## Examples

```bash
# Start a new session
keel session start --implementer claude-code

# Check active session
keel session current

# List all sessions
keel session list

# End the active session
keel session end
```

See [Session Tracking](../features/sessions.md) for more details.
