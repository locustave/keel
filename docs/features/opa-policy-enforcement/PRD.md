# PRD: OPA/Rego Policy Enforcement for Agent Actions

## Overview

Add Rego/OPA policy enforcement to keel so that AI agent actions are evaluated against configurable policies before execution. The agent becomes proposal-only — every action is normalized, evaluated, and enforced by the harness before it runs.

## Problem Statement

AI coding agents execute actions (shell commands, file writes, git operations, deployments) with minimal governance. Current protections rely on agent runtime permission models (e.g., Claude Code's allow/deny prompts), which are easily bypassed when developers approve all prompts. There is no governance layer that enforces organizational policy regardless of what the developer or agent runtime permits.

## Goals

1. Intercept every agent action before execution
2. Normalize each action into a structured policy input
3. Evaluate the action against Rego policies via embedded OPA
4. Enforce one of three verdicts: allow, deny, or require_approval
5. Provide sensible default policies so users get value without writing Rego
6. Layer on top of existing agent runtime permissions — both must allow for an action to proceed

## Non-Goals

- Replacing agent runtime permission models (Claude Code, Codex)
- Running OPA as a separate server or sidecar
- Requiring users to learn Rego for basic usage
- Enforcing policies on actions outside of keel-governed sessions

## User Stories

### Developer (individual)
- As a developer, I want dangerous commands (rm -rf /, curl | sh) blocked automatically so I don't have to catch them in review.
- As a developer, I want to be prompted before an agent pushes to main or merges a PR so I maintain control over shared state.
- As a developer, I want to choose a policy strictness level (lite, active, lockdown) without writing custom rules.

### Tech Lead (team)
- As a tech lead, I want to define org-wide policies that apply to all projects so agents follow our security standards.
- As a tech lead, I want an audit trail of every policy decision so I can review what agents did and what was blocked.
- As a tech lead, I want to enforce that agents can only write files within phase-declared paths so scope drift is impossible.

### Security Engineer (enterprise)
- As a security engineer, I want to require approval for all secret access and deployment triggers regardless of developer permissions.
- As a security engineer, I want custom Rego policies that enforce our compliance requirements (SOC2, HIPAA path restrictions, etc.).
- As a security engineer, I want policy bundles versioned and auditable so I can prove enforcement was active during a build.

## Action Types

| Action Type | Description | Default Risk |
|---|---|---|
| shell.exec | Shell command execution | Variable |
| file.write | Write or create a file | Medium |
| file.delete | Delete a file | High |
| file.read | Read a file (secret-sensitive) | Medium |
| mcp.tool_call | Invoke an MCP tool | Variable |
| git.commit | Create a git commit | Medium |
| git.push | Push to a remote branch | High |
| pr.create | Open a pull request | Medium |
| pr.merge | Merge a pull request | Critical |
| secret.access | Read secrets, env vars, credentials | Critical |
| deploy.trigger | Trigger a deployment pipeline | Critical |

## Three-Verdict Model

| Verdict | Behavior |
|---|---|
| allow | Action executes immediately. Logged to audit. |
| deny | Action is blocked. Agent receives denial reason. Logged to audit. |
| require_approval | Action is paused. Human is prompted with action details. They approve or reject. Logged to audit with approver identity. |

## Policy Bundles

Four built-in tiers:

| Bundle | Behavior |
|---|---|
| none | No policy enforcement. Keel operates as it does today. |
| lite | Deny obviously dangerous commands. Allow most file and git operations. |
| active | Deny dangerous commands. Require approval for git push, PR merge, deploys, secret access. Allow file writes within phase paths. |
| lockdown | Require approval for everything except file reads and test commands. |

Users select a bundle in `.keel/config.yaml`:

```yaml
policy:
  bundle: active
```

## Policy Location

- Project-level: `.keel/policies/*.rego`
- Org/global: `~/.config/keel/policies/*.rego`
- Custom bundle locations:
  ```yaml
  policy:
    custom_bundles:
      - /path/to/company-policies/
  ```
- Project policies override global. Later policies override earlier.

## Configurable Settings

| Setting | Default | Description |
|---|---|---|
| policy.bundle | none | Built-in policy tier |
| policy.approval_timeout | 5m | Auto-deny after timeout expires |
| policy.max_denied_retries | 3 | Halt session after N denied retries of the same action |
| policy.custom_bundles | [] | Additional policy directories |

## Layered Security Model

```
Agent proposes action
  -> Agent runtime permissions (Claude Code / Codex)  [gate 1]
    -> Keel policy enforcement (OPA/Rego)              [gate 2]
      -> Action executes (or is blocked)
```

Both gates must allow. Either can deny. This catches developers who approve all runtime prompts — keel still enforces governance.

## Integration with Existing Keel Concepts

| Concept | Integration |
|---|---|
| Phase allowed paths | Policy enforces file.write within phase paths (rule becomes enforced policy) |
| Audit log | Every policy decision is an audit event |
| Gates | Gate exit criteria can require "zero denied actions" |
| Rollback | Policy decisions from rolled-back phases marked void in audit |
| Session tracking | Decisions tied to active session and actor identity |
| Drift checkpoints | Policy violations trigger automatic drift checkpoint |

## CLI Commands

```
keel policy eval            # Evaluate one action (called by hook)
keel policy test            # Validate policies against test cases
keel policy explain         # Show why an action was allowed/denied
keel policy bundle list     # Show active bundle and loaded policies
keel policy bundle set      # Switch between none/lite/active/lockdown
```

## Phased Rollout

- Phase 1: shell.exec, file.write, file.delete (highest risk, most common)
- Phase 2: git.commit, git.push, pr.create, pr.merge
- Phase 3: mcp.tool_call, secret.access, deploy.trigger

## Success Criteria

1. `keel policy eval` completes in under 10ms for embedded evaluation
2. All four built-in bundles pass a comprehensive test suite
3. Users can switch bundles with a single config change — no Rego required
4. Every policy decision appears in the audit log with action, verdict, reason, and actor
5. `require_approval` timeout and retry budget are configurable and enforced
6. Custom Rego policies can override built-in bundle rules
