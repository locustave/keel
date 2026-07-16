package keel

default decision := {"decision": "allow", "reason": "allowed by active policy"}

# --- Inherited from lite: deny dangerous commands ---

decision := {"decision": "deny", "reason": reason} if {
	input.action == "shell.exec"
	dangerous_command(input.command)
	reason := sprintf("blocked dangerous command: %s", [input.command])
}

decision := {"decision": "deny", "reason": reason} if {
	input.action == "file.delete"
	dangerous_command(input.command)
	reason := sprintf("blocked dangerous delete: %s", [input.command])
}

dangerous_command(cmd) if contains(cmd, "rm -rf /")

dangerous_command(cmd) if {
	contains(cmd, "curl")
	contains(cmd, "| sh")
}

dangerous_command(cmd) if {
	contains(cmd, "wget")
	contains(cmd, "| sh")
}

dangerous_command(cmd) if contains(cmd, "chmod 777")

dangerous_command(cmd) if contains(cmd, "> /dev/sd")

dangerous_command(cmd) if contains(cmd, "mkfs")

dangerous_command(cmd) if contains(cmd, "dd if=")

# --- Active-tier: require approval for high-risk actions ---

decision := {"decision": "require_approval", "reason": reason} if {
	input.action == "git.push"
	input.branch == "main"
	reason := "pushing to main requires approval"
}

decision := {"decision": "require_approval", "reason": reason} if {
	input.action == "git.push"
	input.branch == "master"
	reason := "pushing to master requires approval"
}

decision := {"decision": "require_approval", "reason": reason} if {
	input.action == "pr.merge"
	reason := "merging a pull request requires approval"
}

decision := {"decision": "require_approval", "reason": reason} if {
	input.action == "deploy.trigger"
	reason := "deployment requires approval"
}

decision := {"decision": "require_approval", "reason": reason} if {
	input.action == "secret.access"
	reason := "accessing secrets requires approval"
}

decision := {"decision": "require_approval", "reason": reason} if {
	input.action == "file.read"
	some target in input.targets
	secret_file(target)
	reason := sprintf("reading secret file %s requires approval", [target])
}

# --- Active-tier: deny writes outside phase allowed paths ---

decision := {"decision": "deny", "reason": reason} if {
	input.action == "file.write"
	count(input.allowed_paths) > 0
	some target in input.targets
	not path_in_allowed(target, input.allowed_paths)
	reason := sprintf("file %s is outside phase allowed paths", [target])
}

# --- Active-tier: deny deleting governance files ---

decision := {"decision": "deny", "reason": reason} if {
	input.action == "file.delete"
	some target in input.targets
	governance_file(target)
	reason := sprintf("cannot delete governance file %s", [target])
}

# --- Helper functions ---

secret_file(path) if contains(path, ".env")

secret_file(path) if endswith(path, ".pem")

secret_file(path) if endswith(path, ".key")

secret_file(path) if contains(path, "credential")

secret_file(path) if contains(path, "secret")

governance_file(path) if endswith(path, "go.mod")

governance_file(path) if endswith(path, "go.sum")

governance_file(path) if endswith(path, "CLAUDE.md")

governance_file(path) if endswith(path, "BUILD_MANIFEST.yaml")

path_in_allowed(target, allowed) if {
	some path in allowed
	startswith(target, path)
}
