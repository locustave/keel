package policy

import (
	"encoding/json"
	"strings"
	"time"
)

// PolicyInput is the normalized representation of every agent action sent to OPA for evaluation.
type PolicyInput struct {
	Action       string   `json:"action"`
	Command      string   `json:"command,omitempty"`
	Targets      []string `json:"targets"`
	Risk         string   `json:"risk"`
	Phase        int      `json:"phase"`
	SessionID    string   `json:"session_id"`
	Actor        string   `json:"actor"`
	ActorType    string   `json:"actor_type"`
	Branch       string   `json:"branch"`
	AllowedPaths []string `json:"allowed_paths"`
	Timestamp    string   `json:"timestamp"`
}

// PhaseContext provides session and phase metadata for normalization.
type PhaseContext struct {
	Phase        int
	SessionID    string
	Actor        string
	ActorType    string
	Branch       string
	AllowedPaths []string
}

// Normalize converts a tool name and its JSON input into a PolicyInput.
func Normalize(toolName string, toolInput json.RawMessage, ctx PhaseContext) PolicyInput {
	base := PolicyInput{
		Phase:        ctx.Phase,
		SessionID:    ctx.SessionID,
		Actor:        ctx.Actor,
		ActorType:    ctx.ActorType,
		Branch:       ctx.Branch,
		AllowedPaths: ctx.AllowedPaths,
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
	}

	switch toolName {
	case "Bash":
		var bash struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal(toolInput, &bash)
		base.Action = classifyCommand(bash.Command)
		base.Command = bash.Command
		base.Targets = extractPaths(bash.Command)
		base.Risk = classifyRisk(bash.Command, base.Action)
		return base

	case "Write":
		var write struct {
			FilePath string `json:"file_path"`
		}
		_ = json.Unmarshal(toolInput, &write)
		base.Action = "file.write"
		base.Targets = []string{write.FilePath}
		base.Risk = "medium"
		return base

	case "Edit":
		var edit struct {
			FilePath string `json:"file_path"`
		}
		_ = json.Unmarshal(toolInput, &edit)
		base.Action = "file.write"
		base.Targets = []string{edit.FilePath}
		base.Risk = "medium"
		return base

	case "Read":
		var read struct {
			FilePath string `json:"file_path"`
		}
		_ = json.Unmarshal(toolInput, &read)
		base.Targets = []string{read.FilePath}
		if isSecretPath(read.FilePath) {
			base.Action = "secret.access"
			base.Risk = "high"
		} else {
			base.Action = "file.read"
			base.Risk = classifyReadRisk(read.FilePath)
		}
		return base

	default:
		if isMCPTool(toolName) {
			base.Action = "mcp.tool_call"
			base.Risk = "high"
		} else {
			base.Action = "unknown"
			base.Risk = "medium"
		}
		return base
	}
}

func classifyCommand(cmd string) string {
	if isGitPush(cmd) {
		return "git.push"
	}
	if isGitCommit(cmd) {
		return "git.commit"
	}
	if isPRCreate(cmd) {
		return "pr.create"
	}
	if isPRMerge(cmd) {
		return "pr.merge"
	}
	if isDeploy(cmd) {
		return "deploy.trigger"
	}
	if isFileDelete(cmd) {
		return "file.delete"
	}
	return "shell.exec"
}

func isFileDelete(cmd string) bool {
	// Match rm commands (rm, rm -f, rm -rf, rm -r, etc.)
	trimmed := strings.TrimSpace(cmd)
	if strings.HasPrefix(trimmed, "rm ") {
		return true
	}
	// Also match piped/chained rm: "find ... | xargs rm" or "... && rm ..."
	tokens := strings.Fields(trimmed)
	for _, t := range tokens {
		if t == "rm" {
			return true
		}
	}
	return false
}

func classifyRisk(cmd string, action string) string {
	if matchesDangerous(cmd) {
		return "critical"
	}
	switch action {
	case "git.push":
		return "high"
	case "git.commit":
		return "medium"
	case "pr.merge":
		return "critical"
	case "pr.create":
		return "medium"
	case "deploy.trigger":
		return "critical"
	case "file.delete":
		return "high"
	}
	if matchesBuildTest(cmd) {
		return "low"
	}
	return "medium"
}

func classifyReadRisk(path string) string {
	lower := strings.ToLower(path)
	if strings.Contains(lower, ".env") ||
		strings.HasSuffix(lower, ".pem") ||
		strings.HasSuffix(lower, ".key") ||
		strings.Contains(lower, "credential") ||
		strings.Contains(lower, "secret") {
		return "high"
	}
	return "low"
}

func isGitPush(cmd string) bool {
	return strings.Contains(cmd, "git push")
}

func isGitCommit(cmd string) bool {
	return strings.Contains(cmd, "git commit")
}

func isPRCreate(cmd string) bool {
	return strings.Contains(cmd, "gh pr create") || strings.Contains(cmd, "hub pull-request")
}

func isPRMerge(cmd string) bool {
	return strings.Contains(cmd, "gh pr merge")
}

func isDeploy(cmd string) bool {
	// Explicit deploy commands
	if strings.Contains(cmd, "fly deploy") {
		return true
	}
	// kubectl apply/rollout/set-image are deployment actions
	if strings.Contains(cmd, "kubectl") && (strings.Contains(cmd, "apply") ||
		strings.Contains(cmd, "rollout") || strings.Contains(cmd, "set image") ||
		strings.Contains(cmd, "deploy")) {
		return true
	}
	// terraform apply/destroy are deployment actions
	if strings.Contains(cmd, "terraform") && (strings.Contains(cmd, "apply") ||
		strings.Contains(cmd, "destroy")) {
		return true
	}
	// Cloud CLI deploy commands
	if strings.Contains(cmd, "deploy") && (strings.Contains(cmd, "gcloud") ||
		strings.Contains(cmd, "aws")) {
		return true
	}
	return false
}

func matchesDangerous(cmd string) bool {
	dangerous := []string{
		"rm -rf /",
		"chmod 777",
		"> /dev/sd",
		"mkfs",
		"dd if=",
	}
	for _, d := range dangerous {
		if strings.Contains(cmd, d) {
			return true
		}
	}
	if (strings.Contains(cmd, "curl") || strings.Contains(cmd, "wget")) && strings.Contains(cmd, "| sh") {
		return true
	}
	return false
}

func matchesBuildTest(cmd string) bool {
	prefixes := []string{
		"go test", "go build", "go vet",
		"make test", "make build",
		"npm test", "npm run test",
		"pytest", "python -m pytest",
		"golangci-lint",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(cmd, p) {
			return true
		}
	}
	return false
}

func isSecretPath(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, ".env") ||
		strings.HasSuffix(lower, ".pem") ||
		strings.HasSuffix(lower, ".key") ||
		strings.Contains(lower, "credential") ||
		strings.Contains(lower, "secret")
}

func isMCPTool(toolName string) bool {
	// MCP tools use prefixed naming: "mcp__<server>__<tool>" or "mcp_<name>"
	return strings.HasPrefix(toolName, "mcp_") || strings.HasPrefix(toolName, "mcp__")
}

func extractPaths(cmd string) []string {
	// Simple path extraction - looks for tokens that appear to be file paths
	var paths []string
	tokens := strings.Fields(cmd)
	for _, t := range tokens {
		if strings.Contains(t, "/") || strings.Contains(t, ".") {
			// Skip flags and common non-path tokens
			if strings.HasPrefix(t, "-") || strings.HasPrefix(t, "http") {
				continue
			}
			paths = append(paths, t)
		}
	}
	return paths
}
