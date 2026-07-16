package keel

default decision := {"decision": "require_approval", "reason": "lockdown mode: all actions require approval"}

# --- Inherited from active: deny dangerous commands (deny overrides require_approval) ---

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

# --- Inherited from active: deny writes outside allowed paths ---

decision := {"decision": "deny", "reason": reason} if {
	input.action == "file.write"
	count(input.allowed_paths) > 0
	some target in input.targets
	not path_in_allowed(target, input.allowed_paths)
	reason := sprintf("file %s is outside phase allowed paths", [target])
}

# --- Inherited from active: deny deleting governance files ---

decision := {"decision": "deny", "reason": reason} if {
	input.action == "file.delete"
	some target in input.targets
	governance_file(target)
	reason := sprintf("cannot delete governance file %s", [target])
}

# --- Lockdown-tier: allow file reads of non-secret files ---

decision := {"decision": "allow", "reason": "file read allowed"} if {
	input.action == "file.read"
	not has_secret_target
}

has_secret_target if {
	some target in input.targets
	secret_file(target)
}

# --- Lockdown-tier: allow safe test/build commands ---

decision := {"decision": "allow", "reason": "safe build/test command allowed"} if {
	input.action == "shell.exec"
	safe_command(input.command)
	not dangerous_command(input.command)
}

safe_command(cmd) if startswith(cmd, "go test")

safe_command(cmd) if startswith(cmd, "go build")

safe_command(cmd) if startswith(cmd, "go vet")

safe_command(cmd) if startswith(cmd, "make test")

safe_command(cmd) if startswith(cmd, "make build")

safe_command(cmd) if startswith(cmd, "golangci-lint")

# --- Shared helpers ---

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
