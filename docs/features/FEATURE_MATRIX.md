# Keel Feature Matrix

> Enforcement model: **Enforced** features run deterministically via CLI/hooks and produce durable artifacts.
> **Advisory** features rely on the agent following markdown instructions. **Detected** means skipping
> the feature is caught by `keel verify` or `keel current-phase`, but not prevented.

## CLI Commands

| Feature | Command | Enforcement | If Skipped |
|---------|---------|-------------|------------|
| Bootstrap harness | `keel init` | Enforced | No harness exists; all downstream commands fail |
| Plan phases from TDD | `keel plan-phases` | Enforced | No phase files; `/keel-run` cannot proceed |
| Report current phase | `keel current-phase` | Enforced | N/A (read-only) |
| Start a phase | `keel phase start N` | Enforced | No pre-manifest, no runbook, no git SHA for rollback |
| Close a phase | `keel phase close N` | Enforced | No gate, no rollback DAG, no ledger, no audit; **detected** by `keel verify` and `keel current-phase` |
| Mark phase failed | `keel phase failed N` | Enforced | No failure record; phase appears incomplete, not failed |
| Verify harness | `keel verify` | Enforced | N/A (read-only, but catches orphaned phases) |
| Rollback a phase | `keel rollback N` | Enforced | N/A (user-initiated) |
| Write rollback DAG | `keel rollback write-dag` | Enforced | No rollback capability for that phase |
| Merge feature | `keel merge-feature` | Enforced | Feature phases not in project manifest |
| Session start | `keel session start` | Enforced | No session tracking; auto-created by phase commands |
| Session end | `keel session end` | Enforced | Session stays open; auto-closed when all phases pass |
| Append event | `keel event append` | Enforced | Missing event in session ledger |
| Report (session/phase/tokens/tools/debug) | `keel report *` | Enforced | N/A (read-only) |
| Policy evaluate | `keel policy eval` | Enforced | Action runs without policy check |
| Policy test | `keel policy test` | Enforced | N/A (validation tool) |
| Policy set bundle | `keel policy bundle set` | Enforced | Default bundle applies (`none`) |

## Slash Commands (Agent-Executed)

| Feature | Command | Enforcement | If Skipped |
|---------|---------|-------------|------------|
| Execute a build phase | `/keel-run N` | **Advisory** | Agent builds without governance; no TDD-first workflow |
| Generate harness files | `/keel-create` | **Advisory** | No phase files generated from TDD |
| Draft a feature | `/new-feature "name"` | **Advisory** | No feature workspace; ad-hoc implementation |
| Approve a feature | `/approve-feature slug` | **Advisory** | Feature phases not merged into project |
| Rollback interactively | `/rollback-phase N` | **Advisory** | Agent doesn't follow interactive rollback procedure |

## Hooks

| Feature | Hook | Enforcement | If Skipped |
|---------|------|-------------|------------|
| Preflight directory setup | `keel/hooks/preflight.sh` | Enforced | `.agent/` dirs may not exist; captured by first CLI call |
| Tool availability capture | `preflight_context.py` | Enforced | No preflight event in session ledger |

## Rules (Agent-Read Constraints)

| Rule | File | Enforcement | If Skipped |
|------|------|-------------|------------|
| Pre-flight reads | `keel/rules/pre-flight.md` | **Advisory** | Agent may miss context, build against stale plan |
| Phase state detection | `keel/rules/phase-state.md` | **Advisory** | Agent may execute wrong phase; **detected** by `keel current-phase` |
| Gate requirements | `keel/rules/gates.md` | **Advisory** | Agent may write incomplete gate; **detected** by `keel verify` |
| Allowed/blocked paths | `keel/rules/allowed-paths.md` | **Advisory** | Agent modifies out-of-scope files; no enforcement unless policy active |
| Audit/ledger generation | `keel/rules/audit-ledger.md` | **Advisory** | Missing build ledger or audit log; **detected** by `keel verify` |
| Drift checkpoints | `keel/rules/drift-checkpoints.md` | **Advisory** | No drift tracking; N/A if Drift not installed |
| Stale plan detection | `keel/rules/stale-plan.md` | **Advisory** | Agent builds against outdated phase file |
| Retry/rollback procedures | `keel/rules/retry-rollback.md` | **Advisory** | Agent retries without audit record |
| Data model contracts | `keel/rules/data-model-contract.md` | **Advisory** | Agent builds UI against non-existent backend entity |
| TDD generation rules | `keel/rules/tdd-builder.md` | **Advisory** | TDD may not follow canonical structure |

## Subsystems

| Feature | Subsystem | Enforcement | If Skipped |
|---------|-----------|-------------|------------|
| Pre-phase manifest capture | `internal/snapshot` | Enforced (at phase start) | No diff at close; no rollback DAG file tracking |
| Post-phase manifest + diff | `internal/snapshot` | Enforced (at phase close) | No files_created/files_modified in gate |
| Selective stash (modified files) | `internal/snapshot` | Enforced (at phase close) | Modified files can't be restored on rollback; git fallback only |
| Git SHA capture | `internal/snapshot` | Enforced (at phase start) | No git-based restore; rollback less reliable |
| Rollback DAG generation | `internal/rollback` | Enforced (at phase close) | `keel rollback N` fails with "DAG not found" |
| Gate file writing | `internal/gate` | Enforced (at phase close) | Phase not recognized as complete |
| Build ledger generation | `internal/gate` | Enforced (at phase close) | No human-readable build record; **detected** by `keel verify` |
| Audit log generation | `internal/gate` | Enforced (at phase close) | No human-readable audit trail; **detected** by `keel verify` |
| Run log + run_log.md | `internal/gate` | Enforced (at phase close) | Missing from project timeline |
| Session event tracking | `internal/session` | Enforced (auto-created) | No event ledger; reports empty |
| Session auto-close | `internal/session` | Enforced (when all phases pass) | Session stays open; cosmetic only |
| Runbook generation | `cmd/keel/phase.go` | Enforced (at phase start) | No runbook; agent works from raw phase file |
| Policy evaluation | `internal/policy` | Enforced (when bundle != `none`) | Actions run without guardrails |
| Policy audit trail | `internal/policy` | Enforced (on every eval) | No record of policy decisions |
| Orphaned phase detection | `internal/verify` | **Detected** | `keel verify` warns; `keel current-phase` warns |
| Tech stack detection | `internal/detect` | Enforced (at init) | agent-rules.md has empty tech stack |

## Enforcement Summary

| Category | Enforced | Advisory | Detected (if skipped) |
|----------|----------|----------|----------------------|
| CLI commands | 17 | 0 | — |
| Slash commands | 0 | 5 | — |
| Hooks | 2 | 0 | — |
| Rules | 0 | 10 | 4 of 10 have detection |
| Subsystems | 16 | 0 | 3 of 16 have explicit detection |
| **Total** | **35** | **15** | **7 have detection** |

## Key Gaps

1. **`/keel-run` is entirely advisory.** The agent can skip any step (TDD-first, exit criteria verification, `keel phase close`). The CLI detects orphaned phases after the fact but cannot prevent the skip.

2. **Allowed/blocked path enforcement is advisory** unless the OPA policy bundle is set to `active` or `lockdown`. With `none` or `lite`, the agent can write anywhere.

3. **Stale plan detection is advisory.** No CLI command blocks execution against outdated phase files. The agent must self-check.

4. **Scope expansion handling is advisory.** The agent is instructed to stop and report, but nothing prevents it from modifying out-of-scope files.
