# keel event

Manage keel events.

---

## Usage

```bash
keel event append [flags]
```

## Subcommands

### keel event append

Append an event to the active session ledger. Primarily used by hook scripts to record tool calls and other events.

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--repo` | string | `.` | Path to repository root |
| `--type` | string | required | Event type (e.g., `tool_call_completed`) |
| `--actor-type` | string | `keel` | Actor type: `keel`, `tool`, `hook`, `agent`, `human` |
| `--actor-name` | string | `keel-cli` | Actor name |
| `--phase-id` | string | | Current phase ID (optional) |
| `--tool-name` | string | | Tool name (optional) |
| `--metadata` | string | | JSON metadata string (optional) |
| `--token-usage` | string | | JSON token usage (optional) |

## Examples

```bash
# Record a tool call
keel event append \
  --type tool_call_completed \
  --actor-type tool \
  --actor-name Bash \
  --phase-id phase_2 \
  --tool-name Bash \
  --metadata '{"command":"go test ./...","exit_code":0}'

# Record token usage
keel event append \
  --type tool_call_completed \
  --actor-type agent \
  --actor-name claude \
  --token-usage '{"input_tokens":500,"output_tokens":200,"total_tokens":700}'
```

## Notes

- Events are appended to `.agent/sessions/<active-session>/events.jsonl`
- This command is primarily used by hooks, not called directly
- Each event gets a timestamp automatically
