# /rollback-phase

Interactively roll back a phase.

---

## Usage

```
/rollback-phase <N>
```

**Example:**

```
/rollback-phase 3
```

---

## Workflow

### 1. Dry-Run

The agent runs `keel rollback <N>` (dry-run) and shows the full output:

```
Rollback plan — 2 phase(s) will be unwound:

  Phase 4: Dashboard and Delete
    Created files (4): internal/dashboard/handler.go, ...
    Modified files (2): go.mod, go.sum
    Gate → phase_4.rolled_back.json

  Phase 3: Click Tracking
    Created files (3): internal/api/click.go, ...
    Gate → phase_3.rolled_back.json

Dry run. Run with --confirm to execute.
```

### 2. Confirmation

The agent asks for explicit human confirmation before proceeding. It does not rollback without your approval.

### 3. Execute

```bash
keel rollback <N> --confirm
```

### 4. Git Reset Instructions

The agent prints git reset commands for you to run manually:

```
Git cleanup (run these manually if needed):

  git reset --hard <sha>
```

**The agent never auto-executes git reset.** It prints the commands and lets you decide.

### 5. Final Report

```
Rollback Complete

Phases rolled back: 3, 4
Gate files renamed to .rolled_back.json
Audit logs preserved
Build ledgers preserved

Next step:
Fix the issue, then re-run /keel-run 3
```

---

## Rules

- Always runs dry-run first
- Never executes without explicit human confirmation
- Never auto-executes git reset commands
- Prints the final report and stops
