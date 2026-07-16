# Feature: OPA/Rego Policy Enforcement

feature: opa-policy-enforcement
status: approved
created: 2026-06-26
approved: 2026-07-11
started:
shipped:
deferred:

## Project Phases

Approved phases: 1, 2, 3, 4, 5, 6
First phase to run: /keel-run 1

## Notes

- OPA Go library adds ~15-20MB to binary size (accepted tradeoff for single-binary experience)
- Phased rollout: shell/file actions first, git/PR second, MCP/deploy/secrets third
- Built-in bundles (none/lite/active/lockdown) provide immediate value without Rego knowledge
