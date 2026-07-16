package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewEngine_NoPolicy(t *testing.T) {
	cfg := PolicyConfig{Bundle: "none"}
	engine, err := NewEngine(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if engine == nil {
		t.Fatal("expected engine, got nil")
	}
}

func TestEngine_Evaluate_DefaultAllow(t *testing.T) {
	cfg := PolicyConfig{Bundle: "none"}
	engine, err := NewEngine(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	input := PolicyInput{
		Action:  "shell.exec",
		Command: "go test ./...",
		Risk:    "low",
	}

	verdict, err := engine.Evaluate(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if verdict.Decision != "allow" {
		t.Errorf("expected allow, got %s", verdict.Decision)
	}
}

func TestEngine_Evaluate_WithRegoPolicy(t *testing.T) {
	// Create a temp directory with a simple deny policy
	dir := t.TempDir()
	policy := `package keel

default decision := {"decision": "allow", "reason": "default allow"}

decision := {"decision": "deny", "reason": reason} if {
    input.action == "shell.exec"
    contains(input.command, "rm -rf /")
    reason := "blocked dangerous command"
}
`
	err := os.WriteFile(filepath.Join(dir, "test.rego"), []byte(policy), 0644)
	if err != nil {
		t.Fatalf("failed to write policy: %v", err)
	}

	cfg := PolicyConfig{
		Bundle:        "none",
		CustomBundles: []string{dir},
	}
	engine, err := NewEngine(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Test allow
	input := PolicyInput{
		Action:  "shell.exec",
		Command: "go test ./...",
		Risk:    "low",
	}
	verdict, err := engine.Evaluate(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if verdict.Decision != "allow" {
		t.Errorf("expected allow, got %s (reason: %s)", verdict.Decision, verdict.Reason)
	}

	// Test deny
	input = PolicyInput{
		Action:  "shell.exec",
		Command: "rm -rf /",
		Risk:    "critical",
	}
	verdict, err = engine.Evaluate(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if verdict.Decision != "deny" {
		t.Errorf("expected deny, got %s", verdict.Decision)
	}
	if verdict.Reason != "blocked dangerous command" {
		t.Errorf("expected reason 'blocked dangerous command', got %s", verdict.Reason)
	}
}

func TestEngine_Evaluate_RequireApproval(t *testing.T) {
	dir := t.TempDir()
	policy := `package keel

default decision := {"decision": "allow", "reason": "default allow"}

decision := {"decision": "require_approval", "reason": reason} if {
    input.action == "git.push"
    reason := "pushing requires approval"
}
`
	err := os.WriteFile(filepath.Join(dir, "test.rego"), []byte(policy), 0644)
	if err != nil {
		t.Fatalf("failed to write policy: %v", err)
	}

	cfg := PolicyConfig{
		Bundle:        "none",
		CustomBundles: []string{dir},
	}
	engine, err := NewEngine(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	input := PolicyInput{
		Action: "git.push",
		Risk:   "high",
	}
	verdict, err := engine.Evaluate(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if verdict.Decision != "require_approval" {
		t.Errorf("expected require_approval, got %s", verdict.Decision)
	}
}
