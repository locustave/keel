package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInit_ProducesPolicyHook(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// Initialize git repo (keel init expects a git repo)
	run(t, dir, "git", "init")
	run(t, dir, "git", "config", "user.email", "test@test.com")
	run(t, dir, "git", "config", "user.name", "Test")

	// Run keel init with skip-detect to avoid interactive prompts
	cmd := exec.Command(bin, "init", "--repo", dir, "--skip-detect")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("keel init failed: %v\n%s", err, out)
	}

	// Check policy hook was created
	hookPath := filepath.Join(dir, ".agent", "hooks", "policy-check.sh")
	info, err := os.Stat(hookPath)
	if err != nil {
		t.Fatalf("policy hook not created: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Error("policy hook is not executable")
	}

	// Check hook content contains keel policy eval
	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("failed to read hook: %v", err)
	}
	if !strings.Contains(string(content), "keel policy eval") {
		t.Error("hook does not contain 'keel policy eval'")
	}
	if !strings.Contains(string(content), "--tool") {
		t.Error("hook does not pass --tool flag")
	}
	if !strings.Contains(string(content), "--input") {
		t.Error("hook does not pass --input flag")
	}
}

func TestInit_ProducesKeelConfig(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	run(t, dir, "git", "init")
	run(t, dir, "git", "config", "user.email", "test@test.com")
	run(t, dir, "git", "config", "user.name", "Test")

	cmd := exec.Command(bin, "init", "--repo", dir, "--skip-detect")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("keel init failed: %v\n%s", err, out)
	}

	// Check .keel/config.yaml was created
	configPath := filepath.Join(dir, ".keel", "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf(".keel/config.yaml not created: %v", err)
	}
	if !strings.Contains(string(data), "bundle: none") {
		t.Error("config does not contain default 'bundle: none'")
	}
	if !strings.Contains(string(data), "approval_timeout: 5m") {
		t.Error("config does not contain default 'approval_timeout: 5m'")
	}
}

func TestInit_CreatesPoliciesDir(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	run(t, dir, "git", "init")
	run(t, dir, "git", "config", "user.email", "test@test.com")
	run(t, dir, "git", "config", "user.name", "Test")

	cmd := exec.Command(bin, "init", "--repo", dir, "--skip-detect")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("keel init failed: %v\n%s", err, out)
	}

	policiesDir := filepath.Join(dir, ".keel", "policies")
	info, err := os.Stat(policiesDir)
	if err != nil {
		t.Fatalf(".keel/policies/ not created: %v", err)
	}
	if !info.IsDir() {
		t.Error(".keel/policies is not a directory")
	}
}

func TestInit_RegistersPolicyHookInClaudeSettings(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	run(t, dir, "git", "init")
	run(t, dir, "git", "config", "user.email", "test@test.com")
	run(t, dir, "git", "config", "user.name", "Test")

	cmd := exec.Command(bin, "init", "--repo", dir, "--skip-detect")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("keel init failed: %v\n%s", err, out)
	}

	settingsPath := filepath.Join(dir, ".claude", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("failed to read settings.json: %v", err)
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("failed to parse settings.json: %v", err)
	}

	// Verify hooks section contains policy-check.sh
	if !strings.Contains(string(data), "policy-check.sh") {
		t.Error("settings.json does not reference policy-check.sh hook")
	}
}

func TestPolicyHook_DeniesBlockedAction(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// Set up a project with lite policy
	os.MkdirAll(filepath.Join(dir, ".keel"), 0755)
	os.WriteFile(filepath.Join(dir, ".keel", "config.yaml"), []byte("policy:\n  bundle: lite\n"), 0644)

	// Directly test keel policy eval (the hook's core action)
	cmd := exec.Command(bin, "policy", "eval",
		"--tool", "Bash",
		"--input", `{"command":"rm -rf /"}`)
	cmd.Dir = dir
	_, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("expected non-zero exit for dangerous command, but got exit 0")
	}

	// Verify safe command is allowed
	cmd = exec.Command(bin, "policy", "eval",
		"--tool", "Bash",
		"--input", `{"command":"go test ./..."}`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("expected exit 0 for safe command, got error: %v\n%s", err, out)
	}
}

func run(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", name, args, err, out)
	}
}
