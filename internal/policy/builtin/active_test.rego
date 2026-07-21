package keel

import rego.v1

# Test: safe command is allowed
test_allow_safe_command if {
	result := decision with input as {"action": "shell.exec", "command": "go build ./...", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: dangerous command is denied (inherited from lite)
test_deny_dangerous_command if {
	result := decision with input as {"action": "shell.exec", "command": "rm -rf /", "targets": [], "allowed_paths": []}
	result.decision == "deny"
}

# Test: git push to main requires approval
test_require_approval_git_push_main if {
	result := decision with input as {"action": "git.push", "branch": "main", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: git push to master requires approval
test_require_approval_git_push_master if {
	result := decision with input as {"action": "git.push", "branch": "master", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: git push to feature branch is allowed
test_allow_git_push_feature_branch if {
	result := decision with input as {"action": "git.push", "branch": "feature/foo", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: PR merge requires approval
test_require_approval_pr_merge if {
	result := decision with input as {"action": "pr.merge", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: deploy requires approval
test_require_approval_deploy if {
	result := decision with input as {"action": "deploy.trigger", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: secret access requires approval
test_require_approval_secret_access if {
	result := decision with input as {"action": "secret.access", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: reading .env file requires approval
test_require_approval_read_env if {
	result := decision with input as {"action": "file.read", "targets": [".env"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: reading .pem file requires approval
test_require_approval_read_pem if {
	result := decision with input as {"action": "file.read", "targets": ["server.pem"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: reading normal file is allowed
test_allow_read_normal_file if {
	result := decision with input as {"action": "file.read", "targets": ["src/main.go"], "allowed_paths": []}
	result.decision == "allow"
}

# Test: write within allowed paths is allowed
test_allow_write_in_allowed_paths if {
	result := decision with input as {"action": "file.write", "targets": ["internal/policy/engine.go"], "allowed_paths": ["internal/policy/"]}
	result.decision == "allow"
}

# Test: write outside allowed paths is denied
test_deny_write_outside_allowed_paths if {
	result := decision with input as {"action": "file.write", "targets": ["cmd/main.go"], "allowed_paths": ["internal/policy/"]}
	result.decision == "deny"
}

# Test: write with no allowed_paths is allowed (no restriction)
test_allow_write_no_allowed_paths if {
	result := decision with input as {"action": "file.write", "targets": ["cmd/main.go"], "allowed_paths": []}
	result.decision == "allow"
}

# Test: deleting go.mod is denied
test_deny_delete_gomod if {
	result := decision with input as {"action": "file.delete", "targets": ["go.mod"], "allowed_paths": []}
	result.decision == "deny"
}

# Test: deleting BUILD_MANIFEST.yaml is denied
test_deny_delete_manifest if {
	result := decision with input as {"action": "file.delete", "targets": ["BUILD_MANIFEST.yaml"], "allowed_paths": []}
	result.decision == "deny"
}

# Test: file.delete with dangerous command is denied
test_deny_dangerous_delete if {
	result := decision with input as {"action": "file.delete", "command": "rm -rf /", "targets": ["/"], "allowed_paths": []}
	result.decision == "deny"
}

# Test: mcp.tool_call is allowed (active doesn't restrict MCP by default)
test_allow_mcp_tool_call if {
	result := decision with input as {"action": "mcp.tool_call", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: git.commit is allowed (active doesn't restrict commits)
test_allow_git_commit if {
	result := decision with input as {"action": "git.commit", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: pr.create is allowed (active doesn't restrict PR creation)
test_allow_pr_create if {
	result := decision with input as {"action": "pr.create", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: file.read of normal file is allowed
test_allow_file_read_normal if {
	result := decision with input as {"action": "file.read", "targets": ["internal/main.go"], "allowed_paths": []}
	result.decision == "allow"
}

# Test: reading .key file requires approval
test_require_approval_read_key if {
	result := decision with input as {"action": "file.read", "targets": ["server.key"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: reading credential file requires approval
test_require_approval_read_credential if {
	result := decision with input as {"action": "file.read", "targets": [".aws/credentials"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: file.delete of non-governance file is allowed
test_allow_delete_non_governance if {
	result := decision with input as {"action": "file.delete", "command": "rm temp.txt", "targets": ["temp.txt"], "allowed_paths": []}
	result.decision == "allow"
}

# Test: deleting CLAUDE.md is denied
test_deny_delete_claude_md if {
	result := decision with input as {"action": "file.delete", "targets": ["CLAUDE.md"], "allowed_paths": []}
	result.decision == "deny"
}
