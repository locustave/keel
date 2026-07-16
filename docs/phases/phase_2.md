# Phase 2 — Built-in Policy Bundles

## Objective

Implement the four built-in Rego policy bundles (none, lite, active, lockdown) and embed them in the binary.

## Inputs

- `docs/features/opa-policy-enforcement/PRD.md` — feature requirements
- `docs/features/opa-policy-enforcement/TDD.md` — technical design

## Required Outputs

- `internal/policy/builtin/none.rego` — passthrough policy
- `internal/policy/builtin/lite.rego` — deny dangerous commands
- `internal/policy/builtin/active.rego` — deny dangerous + require_approval for git/deploy/secrets + path enforcement
- `internal/policy/builtin/lockdown.rego` — require_approval for everything except reads and tests
- `internal/policy/builtin/*_test.rego` — Rego unit tests for each bundle
- `internal/policy/bundles_test.go` — Go integration tests

## Tasks

1. Create `internal/policy/builtin/none.rego` (passthrough)
2. Create `internal/policy/builtin/lite.rego` (deny dangerous commands)
3. Create `internal/policy/builtin/active.rego` (deny dangerous + require_approval for git/deploy/secrets + path enforcement)
4. Create `internal/policy/builtin/lockdown.rego` (require_approval for everything except reads and tests)
5. Embed .rego files in the binary using go:embed
6. Write Rego unit tests (*_test.rego) for each bundle
7. Write Go integration tests that evaluate known inputs against each bundle

## Exit Criteria

- `go test ./internal/policy/...` passes
- Each bundle produces correct verdicts for a comprehensive set of test inputs
- Rego tests pass via OPA test runner

## Out of Scope

- CLI commands
- Custom bundle loading from disk
- Hook integration
