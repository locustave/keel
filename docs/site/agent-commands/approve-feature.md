# /approve-feature

Merge an approved feature into the project build plan.

---

## Usage

```
/approve-feature <slug>
```

**Example:**

```
/approve-feature notification-center
```

---

## Workflow

### 1. Dry-Run Merge

The agent runs `keel merge-feature <slug>` (dry-run) and shows what would change:

```
Merge plan for feature: notification-center

Current project phases: 0-6
Feature phases: 1-3

Renumbered:
  Feature phase 1 → Project phase 7
  Feature phase 2 → Project phase 8
  Feature phase 3 → Project phase 9
```

### 2. Blocker Check

The agent reads the feature's PRD and TDD for blockers. If any are found, they are surfaced and must be acknowledged.

### 3. Confirmation

The agent asks for explicit confirmation before executing the merge.

### 4. Execute Merge

```bash
keel merge-feature <slug> --confirm
```

This:
- Renumbers feature phases after the last project phase
- Merges them into `BUILD_MANIFEST.yaml`
- Updates `docs/features/{slug}/STATUS.md` (status: approved)
- Appends references to `docs/PRD.md` and `docs/TDD.md`
- Generates phase files (`docs/phases/phase_N.md` for each new phase)

### 5. Final Report

```
Feature Approved

Feature     : Notification Center
Slug        : notification-center
Phases added: 7, 8, 9

Files modified:
- BUILD_MANIFEST.yaml
- docs/PRD.md
- docs/TDD.md
- docs/features/notification-center/STATUS.md

Files created:
- docs/phases/phase_7.md
- docs/phases/phase_8.md
- docs/phases/phase_9.md

Next step:
Run /keel-run 7 to start building the first feature phase.
```

**The agent stops after the final report.** It does not automatically run `/keel-run`.

---

## Rules

- Always runs dry-run first and shows output before writing
- Does not implement product code
- Does not run `/keel-run` after approval
- Stops completely after the final report
