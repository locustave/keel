# keel policy

OPA/Rego policy enforcement commands.

---

## Usage

```bash
keel policy <subcommand> [flags]
```

## Subcommands

### keel policy eval

```bash
keel policy eval \
  --tool <tool-name> \
  --input '<json>' \
  [--session <id>] \
  [--phase <N>]
```

Evaluate a tool action against loaded policies.

**Flags:**
| Flag | Type | Description |
|------|------|-------------|
| `--tool` | string | Tool name: `Bash`, `Write`, `Edit`, `Read` (required) |
| `--input` | string | Tool input as JSON (required) |
| `--session` | string | Session ID (optional) |
| `--phase` | int | Phase number (optional) |

**Exit codes:**
| Code | Meaning |
|------|---------|
| 0 | Allow — action proceeds |
| 1 | Deny or require_approval — action blocked |

**Output:** Verdict JSON with decision and reason.

This command is called by the pre-tool hook. You rarely call it directly.

---

### keel policy test

```bash
keel policy test [--policies .keel/policies]
```

Run Rego unit tests against policies.

**Flags:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--policies` | string | `.keel/policies` | Directory containing `.rego` and `*_test.rego` files |

Write test files as `*_test.rego` alongside your policy files:

```rego
package keel_test

import rego.v1

test_deny_rm_rf if {
    result := data.keel.decision with input as {"action": "shell.exec", "command": "rm -rf /"}
    result.decision == "deny"
}
```

---

### keel policy explain

```bash
keel policy explain \
  --tool <tool-name> \
  --input '<json>'
```

Show why an action would be allowed or denied. Does not execute the action.

**Flags:**
| Flag | Type | Description |
|------|------|-------------|
| `--tool` | string | Tool name (required) |
| `--input` | string | Tool input as JSON (required) |

**Output:**

```
Action:  git.push
Verdict: require_approval
Reason:  pushing to main requires approval
Risk:    high
Bundle:  active
```

---

### keel policy bundle list

```bash
keel policy bundle list
```

Show the active bundle and all loaded policies.

**Output:**

```
Active bundle: active

Loaded policies:
  1. [builtin] active.rego
  2. [global]  ~/.config/keel/policies/company.rego
  3. [project] .keel/policies/custom.rego

Settings:
  approval_timeout:    5m
  max_denied_retries:  3
```

---

### keel policy bundle set

```bash
keel policy bundle set <tier>
```

Switch the active policy bundle.

**Arguments:** `none`, `lite`, `active`, or `lockdown`

Updates `.keel/config.yaml` with the new bundle setting.

---

## Examples

```bash
# Check current policy setup
keel policy bundle list

# Switch to active enforcement
keel policy bundle set active

# Test what would happen
keel policy explain --tool Bash --input '{"command":"rm -rf /"}'

# Run policy unit tests
keel policy test

# Evaluate directly (used by hooks)
keel policy eval --tool Bash --input '{"command":"go test ./..."}'
```

See [Policy Enforcement](../features/policy.md) for writing custom policies and bundle details.
