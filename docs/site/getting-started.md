# Getting Started

This guide walks through building a project with Keel from scratch. By the end, you will understand every step from empty folder to working product with full audit trail.

---

## Prerequisites

- **Go 1.22+** (Keel is written in Go)
- **Git** (Keel uses git for snapshots and rollback)
- **An AI coding agent** — Claude Code, Codex CLI, or any agent that reads markdown slash commands
- **Keel CLI** installed:

```bash
brew install locustave/keel/keel
```

Or build from source:

```bash
git clone https://github.com/locustave/keel.git
cd keel
go build -o bin/keel ./cmd/keel
```

---

## Step 1 — Create Your Project

```bash
mkdir my-project
cd my-project
git init
```

---

## Step 2 — Write a PRD

The PRD (Product Requirements Document) is the only document you write by hand. It describes **what** you want, not how to build it.

Create `docs/PRD.md`:

```markdown
# My Project — Product Requirements

## Overview
A brief description of what you are building.

## User Stories
1. As a user, I can ...
2. As a user, I can ...

## Requirements
- Requirement 1
- Requirement 2

## Non-Requirements
- What this project will NOT do

## Success Metrics
- How you will know it works
```

You can skip this step — `keel init` will prompt you to create a PRD interactively if one is not found.

---

## Step 3 — Initialize Keel

```bash
keel init
```

Keel does three things:

### 1. PRD Discovery

Keel searches your project for files named `prd*` with extensions `.md`, `.pdf`, `.docx`, or `.html`. What happens depends on what it finds:

| Found | Behavior |
|-------|----------|
| No PRD | Interactive prompt to create one (asks project name, description, goals, audience, features) |
| One PRD | Copies it to `docs/PRD.md` automatically |
| Multiple PRDs | Shows a numbered list, you pick one |

You can also pass `--prd path/to/prd.md` to skip discovery.

### 2. Tech Stack Detection

Keel scans your project files to detect your tech stack. It looks for:

- **Language/runtime** — `go.mod`, `package.json`, `requirements.txt`, `Cargo.toml`, etc.
- **Data storage** — Docker Compose services, connection strings, ORM configs
- **Frontend/UI** — React, Vue, Angular, Svelte, or server-rendered templates
- **Test runner** — `go test`, `jest`, `pytest`, `cargo test`, etc.
- **Deployment target** — Dockerfile, docker-compose.yml, Kubernetes manifests, serverless configs

For each dimension, Keel shows what it detected (or "not detected") and lets you confirm or edit:

```
  Detected tech stack:
    Language / runtime  : Go 1.22
    Data storage        : PostgreSQL
    Frontend / UI       : (not detected)
    Test runner         : go test
    Deployment target   : Docker Compose

  Confirm or edit each value:

  Language / runtime [Go 1.22]:
  Data storage [PostgreSQL]:
  Frontend / UI []: Server-rendered HTML
  Test runner [go test]:
  Deployment target [Docker Compose]:
```

The confirmed stack is written to the `## Tech Stack` section of `agent-rules.md`. Your AI agent reads this before every phase so it never has to guess your stack.

Skip detection with `--skip-detect`.

### 3. Harness Bootstrap

Keel creates the governance structure:

```
my-project/
├── agent-rules.md              # Repo constitution — agent reads this first
├── AGENTS.md                   # Codex agent rules
├── BUILD_MANIFEST.yaml         # Phase manifest (stub, populated in Phase 0)
├── keel/
│   ├── README.md               # Harness reference
│   ├── commands/               # Slash commands the agent reads
│   │   ├── keel-run.md
│   │   ├── new-feature.md
│   │   ├── approve-feature.md
│   │   └── rollback-phase.md
│   ├── rules/                  # Governance rules
│   │   ├── phase-state.md
│   │   ├── gates.md
│   │   ├── allowed-paths.md
│   │   ├── audit-ledger.md
│   │   └── ...
│   ├── hooks/
│   │   └── preflight.sh
│   └── scripts/
│       ├── verify_repo.py
│       └── ...
├── scripts/
│   ├── verify.sh
│   └── verify_phase0.sh
├── docs/
│   ├── PRD.md
│   ├── TDD.template.md
│   ├── phases/
│   │   └── phase_0.md
│   ├── audit/
│   ├── build-ledger/
│   └── decisions/
├── .agent/
│   ├── audit.jsonl
│   ├── run_log.jsonl
│   ├── phase_gates/
│   ├── snapshots/
│   ├── runbooks/
│   ├── hooks/
│   │   └── policy-check.sh
│   └── sessions/
├── .keel/
│   ├── config.yaml             # Policy configuration
│   └── policies/               # Custom Rego policies
├── .claude/
│   └── commands/               # Claude Code slash command adapters
└── .codex/
    └── commands/               # Codex slash command adapters
```

No application code. No tests. Just the governance harness.

---

## Step 4 — Run Phase 0 (Planning)

Open your AI agent (Claude Code, Codex, etc.) in the project and type:

```
/keel-run 0
```

Phase 0 is special — it does not write any product code. The agent:

1. **Reads your PRD** and the confirmed tech stack from `agent-rules.md`
2. **Generates `docs/TDD.md`** — a technical design document with architecture, data model, API contract, and a deliverables section
3. **Generates `BUILD_MANIFEST.yaml`** — the ordered build plan with phases, tasks, and exit criteria
4. **Generates `docs/phases/phase_N.md`** for every phase — each contains allowed paths, tasks, exit criteria, and verification commands
5. **Closes Phase 0** with `keel phase close 0`

---

## Step 5 — Review the Plan

Before building anything, review:

- **`docs/TDD.md`** — Does the architecture make sense?
- **`BUILD_MANIFEST.yaml`** — Are the phases in the right order? Are exit criteria specific enough?
- **`docs/phases/phase_1.md` through `phase_N.md`** — Is each phase's scope reasonable?

You can edit any of these files. The agent reads whatever is there when you start the next phase.

This is the human-in-the-loop checkpoint. Keel gives you a clear moment to review the plan before any code is written.

---

## Step 6 — Build Each Phase

```
/keel-run 1
```

The agent reads the phase file and sees:
- **Allowed paths** — which files it can create or modify
- **Blocked paths** — which files it must not touch
- **Tasks** — what to implement
- **Exit criteria** — what must pass before the phase is done

For each task, the agent follows a test-first workflow:
1. Write the failing test
2. Confirm the test fails
3. Implement the minimum code to pass
4. Confirm the test passes
5. Move to the next task

When all exit criteria pass, the agent closes the phase:

```bash
keel phase close 1 \
  --agent claude --model opus \
  --summary "Implemented database schema and migrations" \
  --criteria-json '[{"criterion":"migration applies cleanly","passed":true}]'
```

Continue with each phase:

```
/keel-run 2
/keel-run 3
...
```

You can review between phases. You can stop and come back tomorrow. You can hand the project to a different agent. The gate files and manifest tell any agent exactly where the project stands.

---

## Step 7 — When Something Goes Wrong

If a phase produces bad results, roll it back:

```
/rollback-phase 3
```

Or from the CLI:

```bash
keel rollback 3           # dry-run: shows what would happen
keel rollback 3 --confirm # executes the rollback
```

Rollback undoes phase 3 **and every phase after it**. Gate files are renamed to `.rolled_back.json` (preserved for audit). You can then fix the issue and re-run:

```
/keel-run 3
/keel-run 4
```

---

## Step 8 — Check Progress

At any point:

```bash
# Which phase is current?
keel current-phase

# Is the harness consistent?
keel verify

# What happened in this session?
keel report session

# How many tokens were used?
keel report tokens
```

---

## What You Get

Every completed phase produces:

| Artifact | Location | Purpose |
|----------|----------|---------|
| Gate record | `.agent/phase_gates/phase_N.gate.json` | Machine-readable pass/fail with exit criteria, git SHAs, files changed |
| Rollback DAG | `.agent/snapshots/phase_N.rollback.json` | How to undo this phase and everything downstream |
| Build ledger | `docs/build-ledger/phase_N_build.md` | Human-readable summary of what was built |
| Audit log | `docs/audit/phase_N.log` | Timestamped record of actions and verification |
| Audit event | `.agent/audit.jsonl` | Append-only project event log |
| Run log | `.agent/run_log.jsonl` | Append-only execution log |
| Session events | `.agent/sessions/<id>/events.jsonl` | Every tool call, token count, and phase transition |

---

## Next Steps

- [Configuration](configuration.md) — Set up policy enforcement and session tracking
- [Policy Enforcement](features/policy.md) — Control what your agent can do with OPA/Rego
- [Feature Workflow](features/feature-workflow.md) — Add features to an existing project
- [How Keel Works](how-keel-works.md) — Understand the architecture in depth
