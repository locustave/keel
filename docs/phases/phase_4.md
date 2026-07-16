# Phase 4 — CLI Commands

## Objective

Implement keel policy eval, test, explain, bundle list, and bundle set CLI commands.

## Inputs

- `docs/features/opa-policy-enforcement/PRD.md` — feature requirements
- `docs/features/opa-policy-enforcement/TDD.md` — technical design

## Required Outputs

- `cmd/keel/policy.go` — cobra subcommands for policy
- Integration tests for each CLI command

## Tasks

1. Add `cmd/keel/policy.go` with cobra subcommands
2. Implement `keel policy eval --tool --input [--session] [--phase]` (exit 0 allow, exit 1 deny)
3. Implement `keel policy test [--policies]` using OPA test runner
4. Implement `keel policy explain --tool --input` (human-readable verdict explanation)
5. Implement `keel policy bundle list` (show active bundle, loaded policies, settings)
6. Implement `keel policy bundle set <tier>` (update .keel/config.yaml)
7. Write integration tests for each CLI command

## Exit Criteria

- `go test ./cmd/keel/...` passes
- `keel policy eval` returns correct exit codes for allow/deny inputs
- `keel policy explain` prints action, verdict, reason, policy file, and bundle
- `keel policy bundle set lockdown` updates config file correctly

## Out of Scope

- Hook generation (keel init integration)
- Phase 2/3 action types
