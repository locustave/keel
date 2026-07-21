# keel init

Bootstrap a keel governance structure into the current project.

---

## Usage

```bash
keel init [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--repo` | string | `.` | Path to the target repository |
| `--prd` | string | | Path to PRD file (auto-searches if not provided) |
| `--force-template` | bool | `false` | Overwrite existing keel template files |
| `--tracking` | string | `local` | Session tracking mode: `local` or `off` |
| `--skip-detect` | bool | `false` | Skip tech stack detection and confirmation |

## What It Does

### 1. PRD Discovery

Searches the repository for files named `prd*` with extensions `.md`, `.pdf`, `.docx`, or `.html`. Skips hidden directories, `node_modules`, `vendor`, and `keel/`. Searches up to 6 levels deep.

| Found | Behavior |
|-------|----------|
| No PRD found | Interactive: prompts to create one. Non-interactive: prints warning. |
| One PRD found | Copies it to `docs/PRD.md` |
| Multiple PRDs found | Interactive: shows numbered list to pick from. Non-interactive: uses first. |
| `--prd` flag provided | Copies the specified file to `docs/PRD.md` |

If `docs/PRD.md` already exists, the copy is skipped.

### 2. Tech Stack Detection

Scans project files to detect language, data storage, frontend, test runner, and deployment target. Shows detected values and prompts for confirmation.

Skip with `--skip-detect`.

### 3. Bootstrap

Creates the complete governance structure:

**Directories:**
- `docs/phases/`, `docs/audit/`, `docs/build-ledger/`, `docs/decisions/`
- `.agent/phase_gates/`, `.agent/runbooks/`, `.agent/snapshots/`, `.agent/hooks/`
- `.keel/policies/`

**Template files:** Copies from embedded template:
- `keel/` (rules, commands, hooks, scripts)
- `.claude/commands/`, `.codex/commands/` (agent adapters)
- `scripts/` (verification scripts)
- `agent-rules.md`, `AGENTS.md`

**Stub files:**
- `BUILD_MANIFEST.yaml`
- `docs/phases/phase_0.md`
- `.agent/phase_gates/phase_0.gate.json` (status: pending)
- `.agent/audit.jsonl`, `.agent/run_log.jsonl`

**Configuration:**
- `.keel/config.yaml` (policy config)
- `.agent/keel/config.yaml` (session tracking config)
- `.agent/hooks/policy-check.sh` (policy enforcement hook)

### 4. Tech Stack Application

Writes the confirmed tech stack to the `## Tech Stack` section of `agent-rules.md`.

## Examples

```bash
# Standard initialization
keel init

# With explicit PRD
keel init --prd path/to/my-requirements.md

# Skip tech detection, no session tracking
keel init --skip-detect --tracking off

# Force overwrite existing template files
keel init --force-template

# Initialize a different directory
keel init --repo /path/to/project
```

## Next Step

After `keel init`, run Phase 0 in your AI agent:

```
/keel-run 0
```
