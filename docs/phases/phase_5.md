# Phase 5 — Hook Integration and keel init

## Objective

Generate the pre-tool hook script via keel init and register it in agent settings so policy enforcement is active during sessions.

## Inputs

- `docs/features/opa-policy-enforcement/PRD.md` — feature requirements
- `docs/features/opa-policy-enforcement/TDD.md` — technical design

## Required Outputs

- Updated `keel init` command to generate `.agent/hooks/policy-check.sh`
- Updated `keel init` to register hook in `.claude/settings.json` and `.codex` equivalent
- Default `.keel/config.yaml` with policy section generated during `keel init`
- `.keel/policies/` directory created during `keel init`
- Integration and end-to-end tests

## Tasks

1. Update keel init to generate `.agent/hooks/policy-check.sh`
2. Update keel init to register hook in `.claude/settings.json` and `.codex` equivalent
3. Generate default `.keel/config.yaml` with policy section during keel init
4. Create `.keel/policies/` directory during keel init
5. Write integration test confirming keel init produces working hook
6. Write end-to-end test: hook invokes keel policy eval and blocks a denied action

## Exit Criteria

- `keel init` in a fresh directory produces a working policy hook
- Hook script correctly passes tool name and input to keel policy eval
- A denied action returns exit 1 from the hook

## Out of Scope

- Phase 2/3 action types (git, deploy, MCP)
