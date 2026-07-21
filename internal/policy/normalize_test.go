package policy

import (
	"encoding/json"
	"testing"
)

func TestNormalize_Bash_ShellExec(t *testing.T) {
	input := json.RawMessage(`{"command":"go test ./..."}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main", AllowedPaths: []string{"internal/policy/"}}

	result := Normalize("Bash", input, ctx)

	if result.Action != "shell.exec" {
		t.Errorf("expected action shell.exec, got %s", result.Action)
	}
	if result.Command != "go test ./..." {
		t.Errorf("expected command 'go test ./...', got %s", result.Command)
	}
	if result.Risk != "low" {
		t.Errorf("expected risk low for test command, got %s", result.Risk)
	}
	if result.Phase != 1 {
		t.Errorf("expected phase 1, got %d", result.Phase)
	}
	if result.SessionID != "s1" {
		t.Errorf("expected session s1, got %s", result.SessionID)
	}
}

func TestNormalize_Bash_DangerousCommand(t *testing.T) {
	input := json.RawMessage(`{"command":"rm -rf /"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "file.delete" {
		t.Errorf("expected action file.delete, got %s", result.Action)
	}
	if result.Risk != "critical" {
		t.Errorf("expected risk critical, got %s", result.Risk)
	}
}

func TestNormalize_Bash_GitPush(t *testing.T) {
	input := json.RawMessage(`{"command":"git push origin main"}`)
	ctx := PhaseContext{Phase: 2, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "git.push" {
		t.Errorf("expected action git.push, got %s", result.Action)
	}
	if result.Risk != "high" {
		t.Errorf("expected risk high, got %s", result.Risk)
	}
}

func TestNormalize_Bash_GitCommit(t *testing.T) {
	input := json.RawMessage(`{"command":"git commit -m \"fix: something\""}`)
	ctx := PhaseContext{Phase: 2, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "feature"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "git.commit" {
		t.Errorf("expected action git.commit, got %s", result.Action)
	}
}

func TestNormalize_Write(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/tmp/test.go","content":"package main"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main", AllowedPaths: []string{"/tmp/"}}

	result := Normalize("Write", input, ctx)

	if result.Action != "file.write" {
		t.Errorf("expected action file.write, got %s", result.Action)
	}
	if len(result.Targets) != 1 || result.Targets[0] != "/tmp/test.go" {
		t.Errorf("expected targets [/tmp/test.go], got %v", result.Targets)
	}
}

func TestNormalize_Edit(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/tmp/test.go","old_string":"foo","new_string":"bar"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Edit", input, ctx)

	if result.Action != "file.write" {
		t.Errorf("expected action file.write, got %s", result.Action)
	}
	if len(result.Targets) != 1 || result.Targets[0] != "/tmp/test.go" {
		t.Errorf("expected targets [/tmp/test.go], got %v", result.Targets)
	}
}

func TestNormalize_Read_HighRiskStillFileRead(t *testing.T) {
	// A file with "token" in name is high-risk but not a secret pattern, stays file.read
	input := json.RawMessage(`{"file_path":"/home/user/auth-token-cache.log"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "file.read" {
		t.Errorf("expected action file.read, got %s", result.Action)
	}
}

func TestNormalize_Read_NormalFile(t *testing.T) {
	input := json.RawMessage(`{"file_path":"internal/policy/engine.go"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "file.read" {
		t.Errorf("expected action file.read, got %s", result.Action)
	}
	if result.Risk != "low" {
		t.Errorf("expected risk low for normal source file, got %s", result.Risk)
	}
}

func TestNormalize_Bash_FileDelete(t *testing.T) {
	input := json.RawMessage(`{"command":"rm -rf build/output"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "file.delete" {
		t.Errorf("expected action file.delete, got %s", result.Action)
	}
	if result.Risk != "high" {
		t.Errorf("expected risk high for file delete, got %s", result.Risk)
	}
}

func TestNormalize_Bash_FileDelete_Simple(t *testing.T) {
	input := json.RawMessage(`{"command":"rm foo.txt"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "file.delete" {
		t.Errorf("expected action file.delete, got %s", result.Action)
	}
}

func TestNormalize_Read_SecretAccess(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/home/user/.env"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "secret.access" {
		t.Errorf("expected action secret.access, got %s", result.Action)
	}
	if result.Risk != "high" {
		t.Errorf("expected risk high for secret access, got %s", result.Risk)
	}
}

func TestNormalize_Read_SecretAccess_PEM(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/etc/ssl/private/server.pem"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "secret.access" {
		t.Errorf("expected action secret.access, got %s", result.Action)
	}
}

func TestNormalize_Read_SecretAccess_Credentials(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/home/user/.aws/credentials"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "secret.access" {
		t.Errorf("expected action secret.access, got %s", result.Action)
	}
}

func TestNormalize_MCP_ToolCall(t *testing.T) {
	input := json.RawMessage(`{"query":"SELECT * FROM users"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("mcp__postgres__query", input, ctx)

	if result.Action != "mcp.tool_call" {
		t.Errorf("expected action mcp.tool_call, got %s", result.Action)
	}
	if result.Risk != "high" {
		t.Errorf("expected risk high for MCP tool call, got %s", result.Risk)
	}
}

func TestNormalize_MCP_ToolCall_SingleUnderscore(t *testing.T) {
	input := json.RawMessage(`{"arg":"value"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("mcp_slack_send", input, ctx)

	if result.Action != "mcp.tool_call" {
		t.Errorf("expected action mcp.tool_call, got %s", result.Action)
	}
}

func TestNormalize_UnknownTool(t *testing.T) {
	input := json.RawMessage(`{"foo":"bar"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("UnknownTool", input, ctx)

	if result.Action != "unknown" {
		t.Errorf("expected action unknown, got %s", result.Action)
	}
}

func TestNormalize_Bash_PRCreate(t *testing.T) {
	input := json.RawMessage(`{"command":"gh pr create --title \"fix: something\" --body \"description\""}`)
	ctx := PhaseContext{Phase: 3, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "feature/foo"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "pr.create" {
		t.Errorf("expected action pr.create, got %s", result.Action)
	}
	if result.Risk != "medium" {
		t.Errorf("expected risk medium for pr.create, got %s", result.Risk)
	}
}

func TestNormalize_Bash_PRMerge(t *testing.T) {
	input := json.RawMessage(`{"command":"gh pr merge 42 --squash"}`)
	ctx := PhaseContext{Phase: 3, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "pr.merge" {
		t.Errorf("expected action pr.merge, got %s", result.Action)
	}
	if result.Risk != "critical" {
		t.Errorf("expected risk critical for pr.merge, got %s", result.Risk)
	}
}

func TestNormalize_Bash_DeployKubectl(t *testing.T) {
	input := json.RawMessage(`{"command":"kubectl apply -f deploy/production.yaml"}`)
	ctx := PhaseContext{Phase: 4, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "deploy.trigger" {
		t.Errorf("expected action deploy.trigger, got %s", result.Action)
	}
	if result.Risk != "critical" {
		t.Errorf("expected risk critical for deploy.trigger, got %s", result.Risk)
	}
}

func TestNormalize_Bash_DeployTerraform(t *testing.T) {
	input := json.RawMessage(`{"command":"terraform apply -auto-approve"}`)
	ctx := PhaseContext{Phase: 4, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "deploy.trigger" {
		t.Errorf("expected action deploy.trigger, got %s", result.Action)
	}
}

func TestNormalize_Bash_DeployFly(t *testing.T) {
	input := json.RawMessage(`{"command":"fly deploy --app myapp"}`)
	ctx := PhaseContext{Phase: 4, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "deploy.trigger" {
		t.Errorf("expected action deploy.trigger, got %s", result.Action)
	}
}

func TestNormalize_Bash_DeployGcloud(t *testing.T) {
	input := json.RawMessage(`{"command":"gcloud run deploy myservice --image gcr.io/proj/img"}`)
	ctx := PhaseContext{Phase: 4, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "deploy.trigger" {
		t.Errorf("expected action deploy.trigger, got %s", result.Action)
	}
}

func TestNormalize_Bash_GitPushForce(t *testing.T) {
	input := json.RawMessage(`{"command":"git push --force origin main"}`)
	ctx := PhaseContext{Phase: 2, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "git.push" {
		t.Errorf("expected action git.push, got %s", result.Action)
	}
}

func TestNormalize_Bash_GitCommitAmend(t *testing.T) {
	input := json.RawMessage(`{"command":"git commit --amend --no-edit"}`)
	ctx := PhaseContext{Phase: 2, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "feature"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "git.commit" {
		t.Errorf("expected action git.commit, got %s", result.Action)
	}
	if result.Risk != "medium" {
		t.Errorf("expected risk medium for git.commit, got %s", result.Risk)
	}
}

func TestNormalize_Read_SecretAccess_Key(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/home/user/.ssh/id_rsa.key"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "secret.access" {
		t.Errorf("expected action secret.access, got %s", result.Action)
	}
}

func TestNormalize_Read_SecretAccess_SecretDir(t *testing.T) {
	input := json.RawMessage(`{"file_path":"/var/run/secrets/kubernetes.io/token"}`)
	ctx := PhaseContext{Phase: 1, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Read", input, ctx)

	if result.Action != "secret.access" {
		t.Errorf("expected action secret.access, got %s", result.Action)
	}
}

func TestNormalize_Bash_PRCreate_Hub(t *testing.T) {
	input := json.RawMessage(`{"command":"hub pull-request -m \"fix something\""}`)
	ctx := PhaseContext{Phase: 3, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "feature"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "pr.create" {
		t.Errorf("expected action pr.create, got %s", result.Action)
	}
}

func TestNormalize_Bash_TerraformDestroy(t *testing.T) {
	input := json.RawMessage(`{"command":"terraform destroy -auto-approve"}`)
	ctx := PhaseContext{Phase: 4, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "deploy.trigger" {
		t.Errorf("expected action deploy.trigger, got %s", result.Action)
	}
}

func TestNormalize_Bash_KubectlRollout(t *testing.T) {
	input := json.RawMessage(`{"command":"kubectl rollout restart deployment/myapp"}`)
	ctx := PhaseContext{Phase: 4, SessionID: "s1", Actor: "claude", ActorType: "agent", Branch: "main"}

	result := Normalize("Bash", input, ctx)

	if result.Action != "deploy.trigger" {
		t.Errorf("expected action deploy.trigger, got %s", result.Action)
	}
}
