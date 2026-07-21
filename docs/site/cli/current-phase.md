# keel current-phase

Report the current phase state of the project.

---

## Usage

```bash
keel current-phase [--repo .]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--repo` | string | `.` | Path to the target repository |

## Output

```
Passed phases : [0, 1, 2]
Next phase    : 3
STATUS: in-progress
```

When all phases are complete:

```
Passed phases : [0, 1, 2, 3, 4, 5]
STATUS: complete
```

## Orphaned Phase Warning

If a phase was started (`keel phase start`) but never closed (`keel phase close`), a warning is shown:

```
WARNING: Phase 3 was started (has pre-manifest) but never closed.
Run: keel phase close 3
```

This happens when the agent crashes or the session is interrupted before proper phase closure.

## How It Works

Scans `.agent/phase_gates/` for gate files. The lowest manifest phase without a `passed` gate is the next phase. Failed and rolled-back gates are not counted as passed.
