package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildBinary builds the keel binary and returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "keel")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/keel/")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build keel: %v\n%s", err, out)
	}
	return bin
}

func TestPolicyEval_Allow(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// No config = bundle "none" = allow everything
	cmd := exec.Command(bin, "policy", "eval",
		"--tool", "Bash",
		"--input", `{"command":"go test ./..."}`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Errorf("expected exit 0 for safe command with no policy, got error: %v\n%s", err, out)
	}
}

func TestPolicyEval_Deny(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// Set up lite bundle config
	os.MkdirAll(filepath.Join(dir, ".keel"), 0755)
	os.WriteFile(filepath.Join(dir, ".keel", "config.yaml"), []byte("policy:\n  bundle: lite\n"), 0644)

	cmd := exec.Command(bin, "policy", "eval",
		"--tool", "Bash",
		"--input", `{"command":"rm -rf /"}`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("expected non-zero exit for dangerous command with lite policy")
	}
	if !strings.Contains(string(out), "DENY") {
		t.Errorf("expected DENY in output, got: %s", out)
	}
}

func TestPolicyExplain_Output(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	os.MkdirAll(filepath.Join(dir, ".keel"), 0755)
	os.WriteFile(filepath.Join(dir, ".keel", "config.yaml"), []byte("policy:\n  bundle: active\n"), 0644)

	cmd := exec.Command(bin, "policy", "explain",
		"--tool", "Bash",
		"--input", `{"command":"rm -rf /tmp/stuff"}`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("explain failed: %v\n%s", err, out)
	}

	output := string(out)
	checks := []string{"Action:", "Risk:", "Verdict:", "Reason:", "Bundle:"}
	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("expected %q in explain output, got:\n%s", check, output)
		}
	}
}

func TestPolicyExplain_DenyDangerous(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	os.MkdirAll(filepath.Join(dir, ".keel"), 0755)
	os.WriteFile(filepath.Join(dir, ".keel", "config.yaml"), []byte("policy:\n  bundle: lite\n"), 0644)

	cmd := exec.Command(bin, "policy", "explain",
		"--tool", "Bash",
		"--input", `{"command":"rm -rf /"}`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("explain failed: %v\n%s", err, out)
	}

	output := string(out)
	if !strings.Contains(output, "deny") {
		t.Errorf("expected 'deny' verdict in output, got:\n%s", output)
	}
	if !strings.Contains(output, "Bundle:   lite") {
		t.Errorf("expected 'Bundle:   lite' in output, got:\n%s", output)
	}
}

func TestPolicyBundleSet(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// Set to lockdown
	cmd := exec.Command(bin, "policy", "bundle", "set", "lockdown")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bundle set failed: %v\n%s", err, out)
	}

	if !strings.Contains(string(out), "lockdown") {
		t.Errorf("expected 'lockdown' in output, got: %s", out)
	}

	// Verify the config file was written
	data, err := os.ReadFile(filepath.Join(dir, ".keel", "config.yaml"))
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}
	if !strings.Contains(string(data), "bundle: lockdown") {
		t.Errorf("expected 'bundle: lockdown' in config, got: %s", data)
	}

	// Change to active
	cmd = exec.Command(bin, "policy", "bundle", "set", "active")
	cmd.Dir = dir
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bundle set failed: %v\n%s", err, out)
	}

	data, err = os.ReadFile(filepath.Join(dir, ".keel", "config.yaml"))
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}
	if !strings.Contains(string(data), "bundle: active") {
		t.Errorf("expected 'bundle: active' in config, got: %s", data)
	}
}

func TestPolicyBundleSet_Invalid(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	cmd := exec.Command(bin, "policy", "bundle", "set", "invalid")
	cmd.Dir = dir
	_, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("expected error for invalid bundle tier")
	}
}

func TestPolicyBundleList(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	os.MkdirAll(filepath.Join(dir, ".keel"), 0755)
	os.WriteFile(filepath.Join(dir, ".keel", "config.yaml"), []byte("policy:\n  bundle: active\n"), 0644)

	cmd := exec.Command(bin, "policy", "bundle", "list")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bundle list failed: %v\n%s", err, out)
	}

	output := string(out)
	if !strings.Contains(output, "Active bundle: active") {
		t.Errorf("expected 'Active bundle: active' in output, got:\n%s", output)
	}
	if !strings.Contains(output, "[builtin]") {
		t.Errorf("expected '[builtin]' in output, got:\n%s", output)
	}
	if !strings.Contains(output, "approval_timeout") {
		t.Errorf("expected 'approval_timeout' in output, got:\n%s", output)
	}
}

func TestPolicyTest_NoFiles(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	cmd := exec.Command(bin, "policy", "test")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("policy test with no files should not error: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "No policy files found") {
		t.Errorf("expected 'No policy files found' message, got: %s", out)
	}
}
