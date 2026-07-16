# Phase 1 — Policy Engine Core

## Objective

Implement the embedded OPA evaluation engine, PolicyInput schema, action normalizer, and policy config loading.

## Inputs

- `docs/features/opa-policy-enforcement/PRD.md` — feature requirements
- `docs/features/opa-policy-enforcement/TDD.md` — technical design

## Required Outputs

- `internal/policy/normalize.go` — PolicyInput struct and Normalize function for Bash, Write, Edit, Read tools
- `internal/policy/normalize_test.go` — unit tests for normalizer
- `internal/policy/engine.go` — Engine struct, NewEngine constructor, Evaluate method using embedded OPA
- `internal/policy/engine_test.go` — unit tests for engine evaluation
- `internal/policy/config.go` — PolicyConfig struct and loader from .keel/config.yaml
- `internal/policy/config_test.go` — unit tests for config loading
- `internal/policy/bundles.go` — collectPolicyPaths and extractBuiltinBundle

## Tasks

1. Create `internal/policy/normalize.go` with PolicyInput struct and Normalize function for Bash, Write, Edit, Read tools
2. Create `internal/policy/engine.go` with Engine struct, NewEngine constructor, and Evaluate method using embedded OPA
3. Create `internal/policy/config.go` with PolicyConfig struct and loader from .keel/config.yaml
4. Create `internal/policy/bundles.go` with collectPolicyPaths and extractBuiltinBundle
5. Write unit tests for normalizer (normalize_test.go)
6. Write unit tests for engine evaluation (engine_test.go)
7. Write unit tests for config loading (config_test.go)

## Exit Criteria

- `go test ./internal/policy/...` passes
- Engine can load a Rego file and evaluate a PolicyInput returning a Verdict
- Normalizer correctly classifies Bash, Write, Edit, Read tool inputs

## Out of Scope

- CLI commands
- Hook integration
- Approval handler
- Audit integration
