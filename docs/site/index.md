# Keel Documentation

Keel is a governance harness for AI coding agents. It wraps your AI agent in rules, phase files, gate records, and audit logs so that it builds your project one phase at a time with full accountability.

Keel does not generate application code. It does not run your tests. It installs governance files into your project that your AI agent reads before touching any code. Those files tell the agent what phase it is working on, which files it can touch, what exit criteria it must meet, and where to record what it did.

---

## Quick Start

```bash
# Install
brew install locustave/keel/keel

# Initialize a new project
mkdir my-project && cd my-project && git init
keel init

# Run Phase 0 (planning) in your AI agent
/keel-run 0

# Build each subsequent phase
/keel-run 1
/keel-run 2
```

See the [Getting Started](getting-started.md) guide for the full walkthrough.

---

## Documentation

### Core Concepts

| Guide | Description |
|-------|-------------|
| [Getting Started](getting-started.md) | End-to-end tutorial: empty folder to working project |
| [How Keel Works](how-keel-works.md) | Architecture, lifecycle, and core concepts |
| [Configuration](configuration.md) | All configuration files and options |

### CLI Reference

| Guide | Description |
|-------|-------------|
| [keel init](cli/init.md) | Bootstrap a project with governance harness |
| [keel phase](cli/phase.md) | Phase lifecycle: start, complete, failed, close |
| [keel plan-phases](cli/plan-phases.md) | Generate build manifest and phase files |
| [keel current-phase](cli/current-phase.md) | Report current phase state |
| [keel verify](cli/verify.md) | Verify harness consistency |
| [keel rollback](cli/rollback.md) | Roll back phases and downstream work |
| [keel session](cli/session.md) | Session lifecycle and tracking |
| [keel report](cli/report.md) | Generate reports from session data |
| [keel policy](cli/policy.md) | OPA/Rego policy enforcement |
| [keel merge-feature](cli/merge-feature.md) | Merge feature phases into project manifest |
| [keel event](cli/event.md) | Append events to the session ledger |

### Agent Commands

| Guide | Description |
|-------|-------------|
| [/keel-run](agent-commands/keel-run.md) | Execute a build phase under governance |
| [/new-feature](agent-commands/new-feature.md) | Draft a feature workspace |
| [/approve-feature](agent-commands/approve-feature.md) | Merge an approved feature into the build plan |
| [/rollback-phase](agent-commands/rollback-phase.md) | Interactively roll back a phase |
| [/keel-create](agent-commands/keel-create.md) | Generate harness from PRD/TDD (Phase 0) |

### Features

| Guide | Description |
|-------|-------------|
| [Phase System](features/phases.md) | How phases, gates, and the build manifest work |
| [Policy Enforcement](features/policy.md) | OPA/Rego policy engine and built-in bundles |
| [Session Tracking](features/sessions.md) | Session lifecycle, events, and reporting |
| [Snapshots and Rollback](features/snapshots.md) | Pre-phase snapshots, rollback DAGs, and undo |
| [Feature Workflow](features/feature-workflow.md) | Draft, review, approve, and build features |
| [Harness Rules](features/rules.md) | Governance rules the agent follows |
| [Audit Trail](features/audit.md) | Audit logs, build ledgers, and event streams |
| [Tech Stack Detection](features/tech-stack.md) | Automatic detection and confirmation |
| [Verification](features/verification.md) | Harness consistency checks |
