# Phase 6 — Extended Action Types

## Objective

Add normalizer support for git, PR, deploy, MCP, and secret action types (phases 2 and 3 of the rollout plan).

## Inputs

- `docs/features/opa-policy-enforcement/PRD.md` — feature requirements
- `docs/features/opa-policy-enforcement/TDD.md` — technical design

## Required Outputs

- Extended normalizer in `internal/policy/normalize.go` for all 11 action types
- Updated Rego tests covering new action types
- Unit tests for each new classification

## Tasks

1. Extend normalizer to classify git.commit, git.push from Bash commands
2. Extend normalizer to classify pr.create, pr.merge from gh/git commands
3. Extend normalizer to classify deploy.trigger from known deploy commands
4. Extend normalizer to classify mcp.tool_call from MCP tool invocations
5. Extend normalizer to classify secret.access from file reads of secret paths
6. Update Rego tests to cover new action types
7. Write unit tests for each new classification

## Exit Criteria

- `go test ./internal/policy/...` passes
- All 11 action types from PRD are correctly classified
- Active bundle correctly applies require_approval to git.push, pr.merge, deploy.trigger, secret.access

## Out of Scope

- New Rego bundles beyond the four built-in tiers
