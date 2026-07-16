# Release Notes — v0.1.0

## Policy Enforcement with OPA/Rego

Keel now evaluates every agent action against Rego policies before execution. Choose a built-in bundle or write your own.

**Three verdicts:**
| Verdict | Effect |
|---------|--------|
| `allow` | Action proceeds silently |
| `deny` | Action blocked, reason logged |
| `require_approval` | Paused for human review |

**Four bundles:**
| Bundle | What it does |
|--------|-------------|
| `none` | No restrictions (default) |
| `lite` | Blocks dangerous shell commands |
| `active` | Denies deploy/push, requires approval for secrets |
| `lockdown` | Requires approval for most writes |

**11 action types** are recognized: `shell.exec`, `file.write`, `file.read`, `file.delete`, `git.commit`, `git.push`, `pr.create`, `pr.merge`, `secret.access`, `mcp.tool_call`, `deploy.trigger`.

```bash
# Set policy bundle
keel policy bundle set active

# Test your policies
keel policy test

# Check what would happen
keel policy explain --tool Bash --input '{"command":"rm -rf /"}'
```

---

## Session & Phase Tracking

- **`keel phase start`** now writes `start.json` and auto-generates a runbook from the phase definition
- **`keel phase close`** now writes gate + filtered events into the session, and generates `run_log.md`
- **Sessions auto-close** when all manifest phases pass
- **Orphaned phases detected** — `keel verify` and `keel current-phase` now warn when a phase was started but never closed

---

## Smarter Snapshots

The snapshot system no longer copies the entire repository at phase start. Instead:
- Phase start saves only the git SHA (one line)
- Phase close diffs manifests, then stashes only modified files from git history

Typical stash size reduction: **95%+**. Rollback works exactly as before.

---

## Feature Drafting Review Gate

`/new-feature` now shows a summary of the PRD, TDD, and phase breakdown before finishing. You can ask questions about any part of the design interactively. The final report only prints after you say "looks good."

---

## Upgrade Guide

```bash
brew upgrade keel
# or
git pull && go build -o bin/keel ./cmd/keel
```

For existing projects, re-run `keel init` to install the policy enforcement hook and default config. Your existing harness files are preserved.

---

## Breaking Changes

None. All changes are additive. The default policy bundle is `none` (no enforcement), matching pre-upgrade behavior.
