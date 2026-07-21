package keel

import rego.v1

# Test: dangerous command is denied (inherited)
test_deny_dangerous if {
	result := decision with input as {"action": "shell.exec", "command": "rm -rf /", "targets": [], "allowed_paths": []}
	result.decision == "deny"
}

# Test: safe test command is allowed
test_allow_go_test if {
	result := decision with input as {"action": "shell.exec", "command": "go test ./...", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: safe build command is allowed
test_allow_go_build if {
	result := decision with input as {"action": "shell.exec", "command": "go build ./...", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: safe vet command is allowed
test_allow_go_vet if {
	result := decision with input as {"action": "shell.exec", "command": "go vet ./...", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: arbitrary shell command requires approval
test_require_approval_arbitrary_shell if {
	result := decision with input as {"action": "shell.exec", "command": "echo hello", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: file read of normal file is allowed
test_allow_read_normal_file if {
	result := decision with input as {"action": "file.read", "targets": ["src/main.go"], "allowed_paths": []}
	result.decision == "allow"
}

# Test: file read of secret file requires approval
test_require_approval_read_secret if {
	result := decision with input as {"action": "file.read", "targets": [".env"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: file write requires approval (lockdown default)
test_require_approval_file_write if {
	result := decision with input as {"action": "file.write", "targets": ["src/main.go"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: git push requires approval
test_require_approval_git_push if {
	result := decision with input as {"action": "git.push", "branch": "feature/foo", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: git commit requires approval
test_require_approval_git_commit if {
	result := decision with input as {"action": "git.commit", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: deleting governance file is denied even in lockdown (deny > require_approval)
test_deny_delete_gomod if {
	result := decision with input as {"action": "file.delete", "targets": ["go.mod"], "allowed_paths": []}
	result.decision == "deny"
}

# Test: golangci-lint is allowed
test_allow_lint if {
	result := decision with input as {"action": "shell.exec", "command": "golangci-lint run", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: file.delete with dangerous command is denied
test_deny_dangerous_delete if {
	result := decision with input as {"action": "file.delete", "command": "rm -rf /", "targets": ["/"], "allowed_paths": []}
	result.decision == "deny"
}

# Test: secret.access requires approval in lockdown (default)
test_require_approval_secret_access if {
	result := decision with input as {"action": "secret.access", "targets": [".env"], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: mcp.tool_call requires approval in lockdown (default)
test_require_approval_mcp_tool_call if {
	result := decision with input as {"action": "mcp.tool_call", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: pr.create requires approval in lockdown
test_require_approval_pr_create if {
	result := decision with input as {"action": "pr.create", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: pr.merge requires approval in lockdown
test_require_approval_pr_merge if {
	result := decision with input as {"action": "pr.merge", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: deploy.trigger requires approval in lockdown
test_require_approval_deploy_trigger if {
	result := decision with input as {"action": "deploy.trigger", "targets": [], "allowed_paths": []}
	result.decision == "require_approval"
}

# Test: make test is allowed in lockdown
test_allow_make_test if {
	result := decision with input as {"action": "shell.exec", "command": "make test", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}

# Test: make build is allowed in lockdown
test_allow_make_build if {
	result := decision with input as {"action": "shell.exec", "command": "make build", "targets": [], "allowed_paths": []}
	result.decision == "allow"
}
