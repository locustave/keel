# How Keel Works

Keel governs AI coding agents through a combination of markdown instructions, CLI commands, and structured artifacts. This page explains the architecture and how the pieces fit together.

---

## Core Principle

Without keel, an AI agent sees your entire project as one task. It makes decisions about scope, ordering, and file boundaries on the fly with no record and no constraints.

With keel, the agent sees one phase at a time. Each phase has defined scope, defined boundaries, defined verification, defined records, and defined undo. The agent does all the work. Keel keeps it in lane.

---

## Architecture

Keel has three layers:

### 1. The CLI (`keel`)

A Go binary that manages structured artifacts. It does not read or write application code. It manages:

- Phase gates (`.agent/phase_gates/`)
- Snapshots and rollback DAGs (`.agent/snapshots/`)
- Sessions and events (`.agent/sessions/`)
- Build manifests (`BUILD_MANIFEST.yaml`)
- Policy evaluation (OPA/Rego)
- Audit logs and build ledgers

### 2. The Harness (`keel/`)

A set of markdown files installed into your project that your AI agent reads. These include:

- **Rules** (`keel/rules/`) — Governance constraints the agent must follow
- **Commands** (`keel/commands/`) — Canonical instructions for slash commands like `/keel-run`
- **Skills** (`keel/skills.md`) — Phase 0 operational procedures

The agent reads these files before modifying any code. They are the agent's instructions.

### 3. The Agent Interface (`.claude/commands/`, `.codex/commands/`)

Thin adapter files that map slash commands (e.g., `/keel-run 1`) to the canonical command instructions in `keel/commands/`. This lets the same commands work in Claude Code, Codex, and any other agent that reads markdown command files.

---

## The Phase Lifecycle

Every phase goes through this lifecycle:

```
┌─────────┐     ┌──────────┐     ┌──────────┐     ┌─────────┐
│  START   │────▶│ EXECUTE  │────▶│  VERIFY  │────▶│  CLOSE  │
│          │     │          │     │          │     │         │
│ snapshot │     │ tasks    │     │ exit     │     │ gate    │
│ pre-SHA  │     │ tests    │     │ criteria │     │ ledger  │
│ runbook  │     │ code     │     │ commands │     │ audit   │
└─────────┘     └──────────┘     └──────────┘     │ rollback│
                                       │          └─────────┘
                                       │ fail
                                       ▼
                                 ┌──────────┐
                                 │  FAILED  │
                                 │          │
                                 │ failed   │
                                 │ gate     │
                                 └──────────┘
```

### Start (`keel phase start N`)

- Captures a pre-phase file manifest (list of all files and their checksums)
- Saves the current git SHA
- Generates an operational runbook from the phase definition
- Emits a `phase_started` session event

### Execute (agent runs tasks)

The agent reads `docs/phases/phase_N.md` and implements each task using a test-first workflow:

1. Write failing test
2. Confirm test fails
3. Implement minimum code to pass
4. Confirm test passes
5. Move to next task

The agent can only modify files listed in the phase's **Allowed Paths**. It must not touch files in the **Blocked Paths**.

### Verify (agent checks exit criteria)

The agent runs every exit criterion command and confirms the expected output. If any criterion fails, the phase is marked as failed.

### Close (`keel phase close N`)

This is the critical step. A single command writes all required artifacts:

- **Gate record** — `.agent/phase_gates/phase_N.gate.json` with status, files changed, exit criteria results, git SHAs
- **Rollback DAG** — `.agent/snapshots/phase_N.rollback.json` with enough information to undo the phase
- **Build ledger** — `docs/build-ledger/phase_N_build.md` with human-readable summary
- **Audit log** — `docs/audit/phase_N.log` with timestamped actions
- **Audit event** — appended to `.agent/audit.jsonl`
- **Run log** — appended to `.agent/run_log.jsonl`
- **Session event** — `phase_completed` event with metadata
- **Selective stash** — only modified files are stashed from git history (not the entire repo)

If all manifest phases are complete, the session auto-closes.

### Failed (`keel phase failed N`)

If exit criteria fail, the agent runs `keel phase failed N` instead. This writes a failed gate record and emits a `phase_failed` session event. The phase can be retried.

---

## Enforcement Model

Keel uses two types of enforcement:

### Enforced (CLI)

CLI commands produce structured artifacts that are machine-verifiable. If `keel phase close` is not run, no gate file exists, and `keel current-phase` / `keel verify` will flag the gap. These are hard constraints.

| Feature | Mechanism |
|---------|-----------|
| Gate files | Written by `keel phase close` — no gate, no record |
| Rollback DAGs | Written by `keel phase close` — no DAG, no undo |
| Audit events | Appended by CLI commands — append-only, cannot be deleted |
| Policy evaluation | Evaluated by pre-tool hook — blocks tool execution on deny |
| Session tracking | Managed by CLI — events are append-only |
| Manifest contiguity | Verified by `keel verify` — phases must be 0..N |

### Advisory (Agent Instructions)

Markdown rules and commands are read by the agent but not enforced by the CLI. The agent follows them because the instructions say to, but there is no runtime block if skipped. Detection mechanisms flag when advisory rules are not followed.

| Feature | Mechanism | Detection |
|---------|-----------|-----------|
| Allowed/blocked paths | Phase file instructions | `keel verify` checks for overlap |
| Stale plan detection | Rule in `keel/rules/stale-plan.md` | Agent checks before executing |
| Scope expansion | Phase file instructions | Agent self-reports |
| Test-first workflow | `keel/commands/keel-run.md` instructions | Visible in build ledger |
| PRD/TDD immutability | Rule prohibiting changes | Visible in git diff |

---

## File Hierarchy

```
project-root/
│
├── agent-rules.md           # Repo constitution — read first by every agent
├── BUILD_MANIFEST.yaml      # Ordered phase plan
│
├── docs/
│   ├── PRD.md               # Product requirements (human-authored)
│   ├── TDD.md               # Technical design (generated in Phase 0)
│   ├── phases/              # One file per phase
│   ├── audit/               # Human-readable audit logs
│   ├── build-ledger/        # Human-readable build records
│   ├── decisions/           # Architecture Decision Records
│   └── features/            # Feature workspaces
│
├── keel/                    # Governance harness (agent reads these)
│   ├── commands/            # Slash command definitions
│   ├── rules/               # Governance rules
│   ├── hooks/               # Preflight scripts
│   └── scripts/             # Verification scripts
│
├── .agent/                  # Machine-managed state
│   ├── phase_gates/         # Gate records (JSON)
│   ├── snapshots/           # Manifests, rollback DAGs, stash
│   ├── sessions/            # Session data and events
│   ├── runbooks/            # Generated operational runbooks
│   ├── hooks/               # Runtime hooks (policy, events)
│   ├── audit.jsonl          # Append-only audit log
│   └── run_log.jsonl        # Append-only run log
│
├── .keel/                   # Policy configuration
│   ├── config.yaml          # Bundle selection and settings
│   └── policies/            # Custom Rego policies
│
├── .claude/commands/        # Claude Code adapters
└── .codex/commands/         # Codex adapters
```

---

## How the Agent Reads Keel

When you type `/keel-run 2`, the following happens:

1. **Claude Code** (or Codex) reads `.claude/commands/keel-run.md`
2. That file says: "Read and execute `keel/commands/keel-run.md`"
3. The agent reads the canonical command, which says:
   - Read `agent-rules.md`
   - Read `BUILD_MANIFEST.yaml`
   - Read all files under `keel/rules/*`
   - Read `docs/phases/phase_2.md`
4. The agent now knows: its scope, its constraints, its tasks, its exit criteria
5. The agent implements the phase
6. The agent runs `keel phase close 2` to write all artifacts

The agent is not calling an API. It is reading markdown files that contain instructions. Keel's power comes from the structure of those instructions, not from runtime enforcement (except for policy evaluation, which uses a pre-tool hook).
