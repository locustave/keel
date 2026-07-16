# Phase 3 — Verdict Enforcement and Approval Handler

## Objective

Implement the verdict enforcer (deny with retry budget, require_approval with interactive prompt and timeout) and audit logging for policy decisions.

## Inputs

- `docs/features/opa-policy-enforcement/PRD.md` — feature requirements
- `docs/features/opa-policy-enforcement/TDD.md` — technical design

## Required Outputs

- `internal/policy/engine.go` — add Enforce method (deny handling, retry tracking, session halt)
- `internal/policy/approval.go` — promptHuman, configurable timeout, auto-deny on expiry
- `internal/policy/approval_test.go` — unit tests for approval handler
- Audit integration (append policy.evaluated events to .agent/audit.jsonl)

## Tasks

1. Add Enforce method to Engine (deny handling, retry tracking, session halt)
2. Create `internal/policy/approval.go` with promptHuman, configurable timeout, auto-deny on expiry
3. Integrate audit logging (append policy.evaluated events to .agent/audit.jsonl)
4. Write unit tests for enforcement (retry budget, halt behavior)
5. Write unit tests for approval handler (timeout, accept, reject)

## Exit Criteria

- `go test ./internal/policy/...` passes
- Denied actions increment retry counter and halt after max_denied_retries
- Approval timeout auto-denies after configured duration
- Every evaluation appends an audit record

## Out of Scope

- CLI commands
- Hook integration
- Phase 2/3 action types (git, deploy, MCP)
