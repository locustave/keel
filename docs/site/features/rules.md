# Harness Rules

Rules are markdown files in `keel/rules/` that your AI agent reads before modifying code. They define governance constraints — what the agent must do, what it must not do, and how it handles edge cases.

Rules are advisory: the agent follows them because the instructions say to, not because of runtime enforcement. However, several rules have detection mechanisms that flag violations after the fact.

---

## Rule Files

### `phase-state.md` — Phase State Management

Defines how phase state is tracked via gate files in `.agent/phase_gates/`.

**Key rules:**
- The lowest manifest phase without a passed gate is the next phase to execute
- Gate files are the source of truth for phase state
- A phase cannot be started if a prior phase has no passed gate
- Rolled-back gates (`.rolled_back.json`) are preserved for audit

### `gates.md` — Gate Record Schema

Defines the required shape of gate files.

**Required fields:**
```json
{
  "phase": 0,
  "name": "Phase Name",
  "status": "passed|failed|pending",
  "timestamp_utc": "ISO timestamp",
  "files_changed": [],
  "commands": [],
  "exit_criteria_results": [
    {"criterion": "description", "passed": true}
  ]
}
```

**Detection:** `keel verify` checks that passed gates have valid exit criteria results.

### `allowed-paths.md` — Path Restrictions

Agents may only modify files within the phase's declared allowed paths and must not touch blocked paths.

**Key rules:**
- Read the `## Allowed Paths` and `## Blocked Paths` sections from the phase file
- Only create/modify files within allowed paths
- Never touch blocked paths (PRD, TDD, manifest, other phase files, keel/ directory)
- If a required change touches a blocked path, stop and report a scope expansion

**Detection:** `keel verify` checks for allowed/blocked path overlap. The `active` and `lockdown` policy bundles enforce path restrictions at runtime.

### `audit-ledger.md` — Audit Requirements

Every phase must produce audit artifacts.

**Required artifacts:**
- `docs/audit/phase_N.log` — human-readable timestamped log
- `docs/build-ledger/phase_N_build.md` — human-readable build summary
- `.agent/audit.jsonl` — append-only event log (one line per major event)
- `.agent/run_log.jsonl` — append-only execution log

**Detection:** `keel verify` checks that passed gates have corresponding build ledgers and audit logs.

### `pre-flight.md` — Pre-Phase Validation

Before starting a phase, the agent must:

1. Read `agent-rules.md`
2. Read `BUILD_MANIFEST.yaml`
3. Read all files under `keel/rules/*`
4. Confirm the requested phase exists in the manifest
5. Confirm the phase file exists
6. Confirm prior phases have passed gates

### `stale-plan.md` — Stale Plan Detection

Before executing a phase, the agent checks whether the phase file is stale.

**Stale indicators:**
- Phase tasks don't match the manifest
- Exit criteria don't match the manifest
- PRD or TDD have been modified since the phase file was generated

**Action:** If stale, stop and tell the user to run `keel plan-phases --confirm`.

### `drift-checkpoints.md` — Drift Detection

If Drift (a scope-drift detection tool) is available:

- Start or reuse a Drift session for the phase
- Create a checkpoint after each green task
- Create a checkpoint after exit criteria pass
- Stop if drift score becomes red

If Drift is not available, proceed with harness-only controls.

### `retry-rollback.md` — Retry and Rollback Logic

When a task fails:

1. Retry the task (up to the configured limit)
2. If retries are exhausted, mark the phase as failed
3. Report the failure with enough context for the human to decide whether to rollback

The agent does not automatically rollback — it reports and waits for human decision.

### `data-model-contract.md` — Backend Model Validation

Ensures backend entities exist before UI implementation begins.

**Key rules:**
- Any phase creating a UI entity must confirm the entity has:
  1. A backend model (struct/class)
  2. A database table or persistent storage schema
  3. A documented API route in `docs/api-contract.md`
- If the backend entity does not exist, stop — do not substitute, hardcode, or create it outside the phase scope
- This prevents the common agent failure mode of building UI against non-existent APIs

### `tdd-builder.md` — TDD Generation Procedure

Used during Phase 0 to generate `docs/TDD.md` from `docs/PRD.md`.

**Procedure:**
1. Read the PRD to understand the product
2. Check `agent-rules.md ## Tech Stack`:
   - If populated (no placeholder dashes), use those values
   - If empty, ask 5 questions: language, storage, UI, test runner, deployment
3. Fill `docs/TDD.template.md` with PRD context and tech answers
4. Replace all `{placeholder}` tokens
5. Write to `docs/TDD.md`

---

## How Rules Are Read

When the agent runs `/keel-run N`, the command instructions say:

```
Before modifying files, read and execute all rules under:
- keel/rules/*
```

The agent reads every rule file and applies the constraints during execution. Rules are not loaded by the CLI — they exist only as markdown instructions for the agent.

---

## Enforcement vs Advisory

| Rule | Type | Detection If Skipped |
|------|------|---------------------|
| Phase state (gate sequence) | Advisory | `keel current-phase` checks gate files |
| Gate schema | Enforced | `keel phase close` writes the correct schema |
| Allowed/blocked paths | Advisory | `keel verify` checks overlap; `active`/`lockdown` policy enforces at runtime |
| Audit artifacts | Enforced | `keel phase close` writes all artifacts |
| Pre-flight validation | Advisory | Agent self-reports |
| Stale plan detection | Advisory | Agent self-reports |
| Drift checkpoints | Advisory | Drift tool reports (if available) |
| Retry/rollback logic | Advisory | Visible in build ledger |
| Data model contract | Advisory | Agent self-reports missing entities |
| TDD generation | Advisory | Phase 0 exit criteria verify TDD exists |
