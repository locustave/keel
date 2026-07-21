# keel plan-phases

Derive a phase plan from the TDD Deliverables DAG and generate phase build files.

---

## Usage

```bash
keel plan-phases [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--tdd` | string | `docs/TDD.md` | Path to the TDD file |
| `--confirm` | bool | `false` | Write `BUILD_MANIFEST.yaml` (default: dry-run) |
| `--start-phase` | int | `0` | Starting phase number |
| `--existing-gates` | string | | Path to phase gates directory |
| `--feature-slug` | string | | Feature slug (writes to `docs/features/{slug}/BUILD_MANIFEST.yaml`) |
| `--title` | string | | Title for the generated manifest |

## How It Works

1. Reads the TDD file and extracts the `## Deliverables` section
2. Builds a dependency graph from deliverable entries
3. Topologically sorts deliverables into phases
4. Generates `BUILD_MANIFEST.yaml` with tasks, exit criteria, and dependencies per phase
5. Generates `docs/phases/phase_N.md` for each phase

## Examples

```bash
# Dry-run: see the plan without writing files
keel plan-phases

# Write the manifest and phase files
keel plan-phases --confirm

# Use a different TDD
keel plan-phases --tdd docs/features/notifications/TDD.md --confirm

# Generate for a feature (writes to docs/features/{slug}/)
keel plan-phases --feature-slug notifications --confirm

# Start numbering from a specific phase
keel plan-phases --start-phase 5 --confirm
```

## When to Use

- **Phase 0** — The agent runs this to generate the initial manifest
- **After TDD changes** — Regenerate phase files to match updated design
- **Feature approval** — Generate phase files for a merged feature

## Notes

- Without `--confirm`, this is a dry-run that shows the plan but writes nothing
- The agent should not run this during product phases — only during Phase 0 or feature approval
- Shows the banner when run (one of the banner commands)
