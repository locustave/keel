package keel

default decision := {"decision": "allow", "reason": "allowed by lite policy"}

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
