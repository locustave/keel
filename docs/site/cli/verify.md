# keel verify

Verify keel harness consistency in the target repository.

---

## Usage

```bash
keel verify [--repo .] [--phase N]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--repo` | string | `.` | Path to the target repository |
| `--phase` | int | `-1` | Additionally verify the gate for a specific phase |

## What It Checks

- Required files exist (harness, rules, commands, scripts, assets)
- Manifest phases are contiguous from 0
- Phase files contain all required sections
- Allowed/blocked paths do not overlap
- Passed gates have build ledgers and audit logs
- Passed gates have valid exit criteria results
- No orphaned phases (started but never closed)
- No stale references to retired concepts

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | All checks passed |
| 1 | One or more checks failed |

See [Verification](../features/verification.md) for full details on every check.
