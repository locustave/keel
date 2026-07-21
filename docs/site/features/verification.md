# Verification

`keel verify` checks that your project's governance harness is consistent and complete. Run it anytime to detect issues.

---

## Usage

```bash
# Verify the entire harness
keel verify

# Also verify a specific phase gate
keel verify --phase 3

# Verify a different repository
keel verify --repo /path/to/project
```

---

## What It Checks

### Required Files

Keel checks that all required harness files exist:

**Root files:**
- `agent-rules.md`
- `keel/README.md`
- `BUILD_MANIFEST.yaml`
- `docs/PRD.md`
- `docs/phases/phase_0.md`
- `scripts/verify.sh`
- `scripts/verify_phase0.sh`
- `scripts/current_phase.sh`
- `scripts/merge_feature.py`

**Rule files** (`keel/rules/`):
- `pre-flight.md`, `phase-state.md`, `allowed-paths.md`, `gates.md`
- `retry-rollback.md`, `audit-ledger.md`, `drift-checkpoints.md`, `stale-plan.md`

**Command files** (`keel/commands/`):
- `preflight.md`, `keel-run.md`, `verify.md`
- `new-feature.md`, `approve-feature.md`, `rollback-phase.md`

**Asset files:**
- `keel/hooks/preflight.sh`
- `keel/scripts/verify_repo.py`, `verify_phase0.py`, `validate_workflows.py`
- `keel/scripts/current_phase.py`, `merge_feature.py`, `preflight_context.py`
- `keel/skills.md`

### Manifest Contiguity

Phase numbers in `BUILD_MANIFEST.yaml` must be contiguous starting from 0. If phases are `[0, 1, 3]` (missing 2), verification fails.

### Phase File Sections

Every `docs/phases/phase_N.md` must contain these sections:

- `## Phase Summary` or `## Phase Goal`
- `## Allowed Paths`
- `## Blocked Paths`
- `## Manifest Tasks` or `## Tasks`
- `## Verification Commands`
- `## Exit Criteria`
- `## Out of Scope`

### Path Overlap

Allowed paths and blocked paths within a phase file must not overlap. If a path appears in both sections, verification fails.

### Passed Gate Artifacts

For every phase with a `passed` gate:
- `docs/build-ledger/phase_N_build.md` must exist
- `docs/audit/phase_N.log` must exist
- `exit_criteria_results` must exist in the gate JSON
- All exit criteria must have `passed: true`

### Orphaned Phases

Phases that have a pre-manifest (`.agent/snapshots/phase_N.pre.manifest.json`) but no gate file and no failed gate file are flagged:

```
phase 3 was started (has pre-manifest) but never closed — run: keel phase close 3
```

### Stale References

Keel scans `agent-rules.md`, `keel/`, `docs/phases/`, and `BUILD_MANIFEST.yaml` for references to retired concepts:

| Stale Reference | Meaning |
|----------------|---------|
| `Agent Inbox` | Retired — replaced by slash commands |
| `HARNESS.md` | Retired — replaced by `keel/README.md` |
| `phase_prompts` | Retired — replaced by `docs/phases/` |
| `harness/` | Retired — replaced by `keel/` |

### Single-Phase Gate Check

With `--phase N`, also verifies that the specific phase has a passed gate with valid data.

---

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | All checks passed |
| 1 | One or more checks failed |

---

## Error Output

Failures are listed one per line:

```
Repository verification failed:
- missing required path: docs/PRD.md
- manifest phases are not contiguous from 0: [0, 1, 3]
- phase 2 missing marker ## Exit Criteria
- phase 3 gate is passed but build ledger is missing
- stale harness/ reference: keel/rules/old-rule.md
- phase 4 was started (has pre-manifest) but never closed — run: keel phase close 4
```

---

## When to Run

- **After `keel init`** — confirm bootstrap succeeded
- **After Phase 0** — confirm all phase files were generated correctly
- **Before starting a phase** — confirm harness is consistent
- **After rollback** — confirm cleanup was complete
- **In CI** — add `keel verify` to your CI pipeline as a harness health check
