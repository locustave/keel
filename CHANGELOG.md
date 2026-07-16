# Changelog

## v0.1.0 — OPA Policy Enforcement & Session Infrastructure

### New Features

#### OPA/Rego Policy Engine
- **Embedded OPA engine** evaluates every agent action (tool call, file write, shell command) against Rego policies before execution
- **Three-verdict model**: `allow`, `deny`, `require_approval` — with structured reasons logged to audit trail
- **Four built-in policy bundles**:
  - `none` — no restrictions (default)
  - `lite` — blocks dangerous shell commands (`rm -rf /`, `curl | bash`, etc.)
  - `active` — denies deploy/push to main, requires approval for secrets
  - `lockdown` — requires approval for most write operations
- **11 normalized action types**: `shell.exec`, `file.write`, `file.read`, `file.delete`, `git.commit`, `git.push`, `pr.create`, `pr.merge`, `secret.access`, `mcp.tool_call`, `deploy.trigger`
- **Action normalizer** classifies tool calls into typed actions with risk levels (low/medium/high/critical)
- **Approval workflow** with configurable timeout and max-denied-retries
- **Custom policy support** — load project-specific `.rego` files from `keel/policies/`
- **CLI commands**: `keel policy eval`, `keel policy test`, `keel policy explain`, `keel policy bundle list`, `keel policy bundle set`
- **Pre-tool hook** (`policy-check.sh`) installed by `keel init` for automatic policy enforcement in Claude Code and Codex

#### Session Lifecycle & Phase Tracking
- **Phase start artifacts**: `keel phase start` now writes `start.json` (phase number, timestamp, session ID) into the session's per-phase directory
- **Phase close artifacts**: `keel phase close` now writes `gate.json`, filtered `events.jsonl`, and gate artifact into the session's per-phase directory
- **Session auto-close**: sessions automatically end when all manifest phases have passed gates
- **`AllPhasesComplete()` API** in `currentphase` package for programmatic completion checks

#### Runbook Generation
- `keel phase start N` auto-generates `.agent/runbooks/phase_N_runbook.md` from `docs/phases/phase_N.md`
- Extracts Objective, Tasks, Exit Criteria, Inputs, Outputs, Out of Scope sections
- Converts task lists to checkbox format for agent consumption
- Skips silently when no phase definition file exists

#### Run Log Markdown
- `keel phase close` now generates `.agent/run_log.md` — a human-readable markdown table from `run_log.jsonl`
- Accumulates across phases: shows Phase, Status (PASS/FAIL), Timestamp, Gate path
- Regenerated on every phase close to stay current

#### Orphaned Phase Detection
- `keel verify` detects phases that were started (have `pre.manifest.json`) but never closed (no gate file) and reports actionable fix command
- `keel current-phase` warns when the next phase appears started but unclosed

#### Feature Review Gate (`/new-feature`)
- After creating draft workspace files, `/new-feature` now outputs a structured summary (problem, goals, approach, phase breakdown with task/criteria counts)
- Enters interactive Q&A loop — human can ask questions about PRD, TDD, or phase plan
- Agent waits for explicit approval ("looks good") before printing the Final Report
- Changes applied across canonical command, template, and all wrapper files

#### Feature Matrix
- New `docs/features/FEATURE_MATRIX.md` — comprehensive table of all keel features with enforcement model (Enforced/Advisory/Detected)

#### Claude Design Brief
- New `docs/claude-design-brief.md` — prompt file for updating GitHub Pages site with OPA policy content and tutorial section

### Improvements

#### Snapshot System Overhaul
- **Before**: `keel phase start` copied the *entire repository* to `.agent/snapshots/stash_N/` (every file, full byte copy)
- **After**: `keel phase start` saves only the git SHA (one line). `keel phase close` diffs pre/post manifests and stashes only modified files via `git show`, typically reducing stash size by 95%+
- New functions: `SavePreSHA()`, `StashFromGit()`, `gitShowFile()`
- Rollback (`RestoreFile`) continues to work unchanged — reads from the same stash directory

#### Phase Close Reliability
- `keel-run.md` now explicitly states: "A phase is NOT complete until `keel phase close` has been run" and "You MUST run `keel phase close` before writing the Final Report"
- Applied to both project and template versions

#### Bootstrap Updates
- `.agent/logs` directory renamed to `.agent/runbooks` (logs was always empty; runbooks are now populated)
- Added `.agent/hooks/` and `.keel/policies/` to bootstrap directory creation
- `keel init` now installs `policy-check.sh` hook and `.keel/config.yaml` with default policy config
- Claude Code settings hook updated to include `policy-check.sh` in `PreToolUse` array
- Codex setup script exports `KEEL_POLICY_HOOK` env var

#### README
- Added comprehensive OPA/Rego policy enforcement documentation
- Added step-by-step tutorial (6 steps) for setting up Rego policies
- Updated project layout to reflect new directories (runbooks, hooks, policies, session phases/artifacts)
- Updated tech stack to mention OPA

### Files Changed (24 modified, 30+ new)

**New Go packages:**
- `internal/policy/` — engine, normalizer, config, approval, bundles (10 files)
- `cmd/keel/policy.go` — CLI commands for policy management

**New Rego policies:**
- `internal/policy/builtin/` — none, lite, active, lockdown bundles + tests (7 files)

**New tests:**
- `cmd/keel/phase_session_test.go` — 6 integration tests for phase start/close session artifacts
- `cmd/keel/policy_test.go`, `policy_hook_test.go` — policy CLI tests
- `internal/policy/*_test.go` — engine, normalizer, config, approval, bundles, enforcement tests

**Modified core:**
- `internal/snapshot/snapshot.go` — replaced full-repo stash with selective git-based stash
- `internal/gate/gate.go` — added selective stash at close, run_log.md generation
- `internal/verify/verify.go` — orphaned phase detection
- `internal/currentphase/current_phase.go` — AllPhasesComplete(), started-but-unclosed warning
- `internal/bootstrap/bootstrap.go` — policy hook, config, directory updates
- `internal/session/hooks.go` — policy hook in Claude/Codex settings
- `cmd/keel/phase.go` — start.json, runbook generation, SavePreSHA
- `cmd/keel/phase_close.go` — session artifacts, auto-close

**Modified commands/templates:**
- `keel/commands/new-feature.md` — review summary + interactive Q&A gate
- `keel/commands/keel-run.md` — strengthened phase close requirement
- `keel/commands/approve-feature.md` — hard stop after final report
- All corresponding files in `assets/keel-template/`, `.claude/commands/`, `.codex/commands/`

### Dependencies

- Added `github.com/open-policy-agent/opa` (OPA Go library) for embedded Rego evaluation
