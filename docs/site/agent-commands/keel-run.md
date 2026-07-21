# /keel-run

Execute a single build phase under governance.

---

## Usage

In your AI agent (Claude Code, Codex, etc.):

```
/keel-run <N>
```

**Examples:**

```
/keel-run 0    ← Phase 0: planning
/keel-run 1    ← Phase 1: first product phase
/keel-run 2    ← Phase 2: second product phase
```

If no phase number is provided, the agent stops and asks for one. It does not default to Phase 1.

---

## What the Agent Does

### 1. Read

The agent reads these files in order:

1. `agent-rules.md` — repo constitution and tech stack
2. `keel/README.md` — harness reference
3. `BUILD_MANIFEST.yaml` — full build plan
4. All files under `keel/rules/*` — governance rules
5. `docs/phases/phase_N.md` — the specific phase to execute

### 2. Validate

Before writing any code:

- Phase number exists in `BUILD_MANIFEST.yaml`
- `docs/phases/phase_N.md` exists
- Phase file matches the manifest (not stale)
- Phase is not blocked
- No unresolved production blockers

If validation fails, the agent stops and reports the issue.

### 3. Start Phase

```bash
keel phase start <N>
```

### 4. Execute Tasks

For each task in the phase file:

1. Write the failing test
2. Confirm the test fails
3. Implement the minimum code to pass
4. Confirm the test passes
5. Run phase verification commands
6. Refactor only if tests stay green

The agent only modifies files listed in the phase's **Allowed Paths**. It must not touch **Blocked Paths**.

### 5. Verify Exit Criteria

Every exit criterion from the phase file is run as a command. Each must produce the expected output.

### 6. Close Phase

```bash
keel phase close <N> \
  --agent claude \
  --model <MODEL> \
  --summary "<what was built>" \
  --criteria-json '[{"criterion":"...","passed":true}]'
```

**The agent must run `keel phase close` before writing the final report.** This is the most critical step — without it, no gate file, no rollback DAG, no audit trail.

### 7. Final Report

After the close command succeeds, the agent prints:

```
Run Phase Report

Requested phase: Phase N
Phase file: docs/phases/phase_N.md

Files changed:
- ...

Tests added or updated:
- ...

Commands run:
- ...

Test results:
- ...

Exit criteria:
- ...

Phase complete: yes
```

---

## Stop Conditions

The agent stops immediately if:

- No phase number was provided
- The phase does not exist in the manifest
- The phase file is missing or stale
- The phase is blocked
- A required change touches blocked paths
- Tests fail for unrelated reasons
- The phase requires scope expansion
- Policy enforcement denies a required action

When stopped, the agent reports what happened and what decision is needed.

---

## Scope Expansion

If the agent needs to modify a file outside the allowed paths, it stops and reports:

```
Scope expansion required.

Requested phase: Phase 2
Required path: internal/auth/middleware.go
Reason: redirect handler needs authentication check

Recommended action:
Update BUILD_MANIFEST.yaml or the phase build file,
then run keel plan-phases --confirm to regenerate.
```

The agent does not modify files outside its scope. It reports the need and waits for the human to decide.

---

## Rules the Agent Follows

During `/keel-run`, the agent reads and follows all rules under `keel/rules/`:

- **Phase state** — confirm prior phases are complete
- **Allowed/blocked paths** — stay within scope
- **Gates** — write valid gate records
- **Audit** — produce all required audit artifacts
- **Stale plan** — verify phase file is current
- **Drift** — create checkpoints if Drift is available
- **Retry/rollback** — handle failures correctly

---

## Immutable Files

The agent must not modify during a product phase:

- `docs/PRD.md`
- `docs/TDD.md`
- `BUILD_MANIFEST.yaml`
- `docs/phases/*.md` (including other phase files)
- `keel/` directory
- `HARNESS_EXECUTION_PLAN.yaml` (retired — do not read or update)
