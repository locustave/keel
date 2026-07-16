package policy

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
	"github.com/open-policy-agent/opa/v1/tester"

	"keel/internal/policy/builtin"
)

// --- Rego unit test runner ---

func TestRegoUnitTests_Lite(t *testing.T) {
	runRegoTests(t, "lite", builtin.LiteRego)
}

func TestRegoUnitTests_Active(t *testing.T) {
	runRegoTests(t, "active", builtin.ActiveRego)
}

func TestRegoUnitTests_Lockdown(t *testing.T) {
	runRegoTests(t, "lockdown", builtin.LockdownRego)
}

func runRegoTests(t *testing.T, bundle string, policySource string) {
	t.Helper()

	testFile := filepath.Join("builtin", bundle+"_test.rego")
	testSource, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("failed to read test file %s: %v", testFile, err)
	}

	files := map[string]string{
		bundle + ".rego":      policySource,
		bundle + "_test.rego": string(testSource),
	}

	modules := make(map[string]*ast.Module, len(files))
	for name, src := range files {
		parsed, err := ast.ParseModuleWithOpts(name, src, ast.ParserOptions{RegoVersion: ast.RegoV1})
		if err != nil {
			t.Fatalf("failed to parse %s: %v", name, err)
		}
		modules[name] = parsed
	}

	runner := tester.NewRunner().SetModules(modules)
	ch, err := runner.RunTests(context.Background(), nil)
	if err != nil {
		t.Fatalf("failed to run Rego tests: %v", err)
	}

	var failures int
	for result := range ch {
		if result.Fail {
			t.Errorf("FAIL: %s", result.Name)
			failures++
		} else if result.Error != nil {
			t.Errorf("ERROR: %s: %v", result.Name, result.Error)
			failures++
		}
	}
	if failures > 0 {
		t.Fatalf("%d Rego test(s) failed for %s bundle", failures, bundle)
	}
}

// --- Go integration tests: verify each bundle produces correct verdicts ---

func TestBundle_None_AllowsEverything(t *testing.T) {
	engine, err := NewEngine(PolicyConfig{Bundle: "none"})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	cases := []PolicyInput{
		{Action: "shell.exec", Command: "rm -rf /", Risk: "critical"},
		{Action: "git.push", Risk: "high"},
		{Action: "file.write", Targets: []string{"anything.go"}},
	}

	for _, input := range cases {
		v, err := engine.Evaluate(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if v.Decision != "allow" {
			t.Errorf("none bundle should allow %s, got %s", input.Action, v.Decision)
		}
	}
}

func TestBundle_Lite_DenyDangerous_AllowSafe(t *testing.T) {
	engine, err := NewEngine(PolicyConfig{Bundle: "lite"})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	// Should deny
	v, err := engine.Evaluate(PolicyInput{Action: "shell.exec", Command: "rm -rf /", Targets: []string{}, AllowedPaths: []string{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Decision != "deny" {
		t.Errorf("expected deny for rm -rf /, got %s", v.Decision)
	}

	// Should allow
	v, err = engine.Evaluate(PolicyInput{Action: "shell.exec", Command: "go test ./...", Targets: []string{}, AllowedPaths: []string{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Decision != "allow" {
		t.Errorf("expected allow for go test, got %s", v.Decision)
	}

	// Lite doesn't restrict git push
	v, err = engine.Evaluate(PolicyInput{Action: "git.push", Branch: "main", Targets: []string{}, AllowedPaths: []string{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.Decision != "allow" {
		t.Errorf("expected allow for git push in lite, got %s", v.Decision)
	}
}

func TestBundle_Active_RequireApproval(t *testing.T) {
	engine, err := NewEngine(PolicyConfig{Bundle: "active"})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	tests := []struct {
		name     string
		input    PolicyInput
		expected string
	}{
		{"safe command", PolicyInput{Action: "shell.exec", Command: "go test ./...", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
		{"dangerous command", PolicyInput{Action: "shell.exec", Command: "rm -rf /", Targets: []string{}, AllowedPaths: []string{}}, "deny"},
		{"git push main", PolicyInput{Action: "git.push", Branch: "main", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"git push feature", PolicyInput{Action: "git.push", Branch: "feature/foo", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
		{"pr merge", PolicyInput{Action: "pr.merge", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"deploy", PolicyInput{Action: "deploy.trigger", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"secret access", PolicyInput{Action: "secret.access", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"read env file", PolicyInput{Action: "file.read", Targets: []string{".env"}, AllowedPaths: []string{}}, "require_approval"},
		{"read normal file", PolicyInput{Action: "file.read", Targets: []string{"main.go"}, AllowedPaths: []string{}}, "allow"},
		{"write in allowed path", PolicyInput{Action: "file.write", Targets: []string{"internal/policy/engine.go"}, AllowedPaths: []string{"internal/policy/"}}, "allow"},
		{"write outside allowed path", PolicyInput{Action: "file.write", Targets: []string{"cmd/main.go"}, AllowedPaths: []string{"internal/policy/"}}, "deny"},
		{"write with no path restriction", PolicyInput{Action: "file.write", Targets: []string{"cmd/main.go"}, AllowedPaths: []string{}}, "allow"},
		{"delete go.mod", PolicyInput{Action: "file.delete", Targets: []string{"go.mod"}, AllowedPaths: []string{}}, "deny"},
		{"dangerous delete", PolicyInput{Action: "file.delete", Command: "rm -rf /", Targets: []string{"/"}, AllowedPaths: []string{}}, "deny"},
		{"mcp tool call allowed", PolicyInput{Action: "mcp.tool_call", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := engine.Evaluate(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if v.Decision != tt.expected {
				t.Errorf("expected %s, got %s (reason: %s)", tt.expected, v.Decision, v.Reason)
			}
		})
	}
}

func TestBundle_Lockdown_RequireApprovalByDefault(t *testing.T) {
	engine, err := NewEngine(PolicyConfig{Bundle: "lockdown"})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	tests := []struct {
		name     string
		input    PolicyInput
		expected string
	}{
		{"dangerous command denied", PolicyInput{Action: "shell.exec", Command: "rm -rf /", Targets: []string{}, AllowedPaths: []string{}}, "deny"},
		{"safe test allowed", PolicyInput{Action: "shell.exec", Command: "go test ./...", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
		{"safe build allowed", PolicyInput{Action: "shell.exec", Command: "go build ./...", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
		{"safe vet allowed", PolicyInput{Action: "shell.exec", Command: "go vet ./...", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
		{"golangci-lint allowed", PolicyInput{Action: "shell.exec", Command: "golangci-lint run", Targets: []string{}, AllowedPaths: []string{}}, "allow"},
		{"arbitrary command requires approval", PolicyInput{Action: "shell.exec", Command: "echo hello", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"read normal file allowed", PolicyInput{Action: "file.read", Targets: []string{"main.go"}, AllowedPaths: []string{}}, "allow"},
		{"read secret requires approval", PolicyInput{Action: "file.read", Targets: []string{".env"}, AllowedPaths: []string{}}, "require_approval"},
		{"file write requires approval", PolicyInput{Action: "file.write", Targets: []string{"main.go"}, AllowedPaths: []string{}}, "require_approval"},
		{"git push requires approval", PolicyInput{Action: "git.push", Branch: "feature", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"git commit requires approval", PolicyInput{Action: "git.commit", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
		{"delete go.mod denied", PolicyInput{Action: "file.delete", Targets: []string{"go.mod"}, AllowedPaths: []string{}}, "deny"},
		{"dangerous delete denied", PolicyInput{Action: "file.delete", Command: "rm -rf /", Targets: []string{"/"}, AllowedPaths: []string{}}, "deny"},
		{"secret access requires approval", PolicyInput{Action: "secret.access", Targets: []string{".env"}, AllowedPaths: []string{}}, "require_approval"},
		{"mcp tool requires approval", PolicyInput{Action: "mcp.tool_call", Targets: []string{}, AllowedPaths: []string{}}, "require_approval"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := engine.Evaluate(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if v.Decision != tt.expected {
				t.Errorf("expected %s, got %s (reason: %s)", tt.expected, v.Decision, v.Reason)
			}
		})
	}
}

// Helper to suppress unused import warnings
var _ = rego.New
