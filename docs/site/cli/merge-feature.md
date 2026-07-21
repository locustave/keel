# keel merge-feature

Merge a feature's phase plan into the project `BUILD_MANIFEST.yaml`.

---

## Usage

```bash
# Dry-run (default)
keel merge-feature <slug>

# Execute the merge
keel merge-feature <slug> --confirm
```

## Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `slug` | yes | Feature slug (e.g., `notification-center`) |

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--confirm` | bool | `false` | Write changes (default: dry-run) |

## What It Does

1. Reads the feature manifest from `docs/features/{slug}/BUILD_MANIFEST.yaml`
2. Reads the project manifest from `BUILD_MANIFEST.yaml`
3. Renumbers feature phases sequentially after the last project phase
4. Merges the renumbered phases into the project manifest
5. Generates phase build files for the new phases

**Example:** If the project has phases 0-5 and the feature has phases 1-3, the feature phases become 6, 7, 8.

## Dry-Run Output

```
Merge plan for feature: notification-center

Current project phases: 0-5
Feature phases: 1-3

Renumbered:
  Feature phase 1 → Project phase 6
  Feature phase 2 → Project phase 7
  Feature phase 3 → Project phase 8

Run with --confirm to write changes.
```

## Notes

- Always dry-run first to review the merge plan
- This command is typically called by `/approve-feature`, not directly
- Does not implement product code
- Does not modify the feature workspace files
