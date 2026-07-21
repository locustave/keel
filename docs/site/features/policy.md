# Policy Enforcement

Keel evaluates every agent tool action against OPA/Rego policies before execution. This gives you control over what your AI agent can do, from permissive (allow everything) to restrictive (require approval for most writes).

---

## How It Works

When an AI agent calls a tool (run a shell command, write a file, read a file), the pre-tool hook intercepts the call and passes it to `keel policy eval`. The policy engine:

1. **Normalizes** the tool call into a standard action type
2. **Evaluates** the action against loaded Rego policies
3. **Returns a verdict**: `allow`, `deny`, or `require_approval`

```
Agent calls Bash("git push origin main")
    │
    ▼
Pre-tool hook intercepts
    │
    ▼
keel policy eval --tool Bash --input '{"command":"git push origin main"}'
    │
    ▼
Normalize: action = "git.push"
    │
    ▼
Evaluate against active policy bundle
    │
    ▼
Verdict: "require_approval" (if active/lockdown bundle)
    │
    ▼
Prompt human for approval (or auto-deny on timeout)
```

---

## Action Types

Keel recognizes 11 action types. Every tool call is classified into one:

| Action | Triggered By | Description |
|--------|-------------|-------------|
| `shell.exec` | Bash (general commands) | Any shell command not classified as another type |
| `file.write` | Write, Edit tools | Creating or modifying files |
| `file.read` | Read tool (non-secrets) | Reading files |
| `file.delete` | Bash with `rm` | Deleting files |
| `secret.access` | Read tool on `.env`, `.pem`, `.key`, credentials | Accessing sensitive files |
| `git.commit` | Bash with `git commit` | Creating git commits |
| `git.push` | Bash with `git push` | Pushing to remote |
| `pr.create` | Bash with `gh pr create` or `hub pull-request` | Creating pull requests |
| `pr.merge` | Bash with `gh pr merge` | Merging pull requests |
| `deploy.trigger` | Bash with `kubectl`, `terraform`, `fly`, `gcloud`, `aws` | Deployment commands |
| `mcp.tool_call` | MCP tool invocations | External tool calls via MCP |

---

## Verdicts

Every policy evaluation returns one of three verdicts:

| Verdict | Effect |
|---------|--------|
| `allow` | Action proceeds. Exit code 0. |
| `deny` | Action is blocked. Reason is logged. Exit code 1. |
| `require_approval` | Action pauses. Human is prompted to approve or deny within the timeout. |

### Approval Flow

When a `require_approval` verdict is returned:

1. Keel prints the action details, reason, and timeout duration
2. Waits for human input: `y` to approve, `N` to deny
3. If the timeout expires, the action is auto-denied
4. The decision is logged to the audit trail

---

## Built-in Bundles

Keel ships four policy bundles, from most permissive to most restrictive:

### `none` (default)

No enforcement. Every action is allowed.

```
allow everything
```

Use when you trust the agent fully or are just getting started.

### `lite`

Blocks known dangerous shell commands. Everything else is allowed.

**Denied commands:**
- `rm -rf /`
- `curl ... | sh` or `wget ... | sh` (piped execution)
- `chmod 777`
- `mkfs`
- `dd if=`

Use as a safety net against obviously destructive commands.

### `active`

Balanced enforcement. Includes everything in `lite`, plus:

**Requires approval for:**
- `git.push` to `main` or `master` branches
- `pr.merge`
- `deploy.trigger`
- `secret.access`

**Denies:**
- `file.write` outside phase allowed paths
- Deleting governance files (`go.mod`, `go.sum`, `CLAUDE.md`, `BUILD_MANIFEST.yaml`)

Use for production projects where you want control over deployments and secrets.

### `lockdown`

Default-deny. Most actions require human approval.

**Allows without approval:**
- `file.read` (non-secrets)
- Safe commands: `go test`, `make test`, `golangci-lint`, `npm test`

**Requires approval for:**
- Everything else

Use when running an untrusted agent or working with sensitive codebases.

---

## Switching Bundles

```bash
# View current bundle and loaded policies
keel policy bundle list

# Switch to a different bundle
keel policy bundle set active
keel policy bundle set lockdown

# Switch back to no enforcement
keel policy bundle set none
```

The active bundle is stored in `.keel/config.yaml`.

---

## Testing Policies

### Explain Mode

See what would happen for a specific action without executing it:

```bash
# Would this command be allowed?
keel policy explain --tool Bash --input '{"command":"git push origin main"}'

# Output:
# Action:  git.push
# Verdict: require_approval
# Reason:  pushing to main requires approval
# Risk:    high
# Bundle:  active
```

### Rego Unit Tests

Write `_test.rego` files alongside your custom policies:

```bash
# Run policy tests
keel policy test

# Test specific directory
keel policy test --policies .keel/policies
```

---

## Writing Custom Policies

Create `.rego` files in `.keel/policies/`. Policies must use the `keel` package and return a `decision` object.

### Example: Block Deployments on Fridays

```rego
package keel

import rego.v1

decision := {"decision": "deny", "reason": "no deployments on Fridays"} if {
    input.action == "deploy.trigger"
    day := time.weekday(time.now_ns())
    day == "Friday"
}
```

### Example: Require Approval for Large File Writes

```rego
package keel

import rego.v1

decision := {"decision": "require_approval", "reason": "large file write requires review"} if {
    input.action == "file.write"
    count(input.targets) > 5
}
```

### Policy Input Schema

Your Rego policies receive this input:

```json
{
  "action": "file.write",
  "command": "write to internal/api/handler.go",
  "targets": ["internal/api/handler.go"],
  "risk": "medium",
  "phase": 2,
  "session_id": "abc-123",
  "actor": "claude",
  "actor_type": "agent",
  "branch": "main",
  "allowed_paths": ["internal/api/", "internal/db/"],
  "timestamp": "2026-07-20T14:00:00Z"
}
```

### Decision Format

Your policy must return:

```json
{
  "decision": "allow|deny|require_approval",
  "reason": "human-readable explanation"
}
```

---

## Policy Loading Order

Policies are loaded and merged in this order. Later policies take priority:

1. **Built-in bundle** — embedded in the keel binary (selected by `config.bundle`)
2. **Global user policies** — `~/.config/keel/policies/*.rego`
3. **Custom bundle directories** — paths listed in `config.custom_bundles`
4. **Project policies** — `.keel/policies/*.rego`

---

## Retry and Halt

If an action is denied, the agent may retry. Keel tracks consecutive denials per action type. After `max_denied_retries` (default: 3) consecutive denials, the engine halts and refuses all further actions until reset.

This prevents agents from brute-forcing around policy restrictions.

---

## Audit Trail

Every policy evaluation is logged:

- **Allow** — logged silently to `.agent/audit.jsonl`
- **Deny** — logged with reason, printed to stderr
- **Require approval** — logged with the human's decision (approved or denied)

Query the audit trail to see all policy decisions for a session:

```bash
keel report tools    # shows tool call counts and failure rates
```
