package policy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestEnforce_Allow(t *testing.T) {
	auditDir := t.TempDir()
	auditPath := filepath.Join(auditDir, "audit.jsonl")

	engine := &Engine{
		config:       PolicyConfig{MaxDeniedRetries: 3},
		retryTracker: make(map[string]int),
		auditPath:    auditPath,
	}

	input := PolicyInput{Action: "shell.exec", Command: "go test ./..."}
	verdict := Verdict{Decision: "allow", Reason: "allowed by policy"}

	code := engine.Enforce(input, verdict)
	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	// Verify audit record was written
	assertAuditRecordExists(t, auditPath, "allow")
}

func TestEnforce_Deny(t *testing.T) {
	auditDir := t.TempDir()
	auditPath := filepath.Join(auditDir, "audit.jsonl")

	engine := &Engine{
		config:       PolicyConfig{MaxDeniedRetries: 3},
		retryTracker: make(map[string]int),
		auditPath:    auditPath,
	}

	input := PolicyInput{Action: "shell.exec", Command: "rm -rf /"}
	verdict := Verdict{Decision: "deny", Reason: "blocked dangerous command"}

	code := engine.Enforce(input, verdict)
	if code != 1 {
		t.Errorf("expected exit code 1, got %d", code)
	}

	assertAuditRecordExists(t, auditPath, "deny")
}

func TestEnforce_DenyRetryBudget(t *testing.T) {
	auditDir := t.TempDir()
	auditPath := filepath.Join(auditDir, "audit.jsonl")

	engine := &Engine{
		config:       PolicyConfig{MaxDeniedRetries: 3},
		retryTracker: make(map[string]int),
		auditPath:    auditPath,
	}

	input := PolicyInput{Action: "shell.exec", Command: "rm -rf /"}
	verdict := Verdict{Decision: "deny", Reason: "blocked"}

	// First two denials should not halt
	for i := 0; i < 2; i++ {
		code := engine.Enforce(input, verdict)
		if code != 1 {
			t.Errorf("retry %d: expected exit code 1, got %d", i, code)
		}
		if engine.Halted() {
			t.Errorf("retry %d: should not be halted yet", i)
		}
	}

	// Third denial should trigger halt
	code := engine.Enforce(input, verdict)
	if code != 1 {
		t.Errorf("expected exit code 1 on halt, got %d", code)
	}
	if !engine.Halted() {
		t.Error("expected engine to be halted after max denied retries")
	}
}

func TestEnforce_DenyDifferentActionsDontShareBudget(t *testing.T) {
	auditDir := t.TempDir()
	auditPath := filepath.Join(auditDir, "audit.jsonl")

	engine := &Engine{
		config:       PolicyConfig{MaxDeniedRetries: 2},
		retryTracker: make(map[string]int),
		auditPath:    auditPath,
	}

	verdict := Verdict{Decision: "deny", Reason: "blocked"}

	// One denial of action A
	engine.Enforce(PolicyInput{Action: "shell.exec", Command: "rm -rf /"}, verdict)
	// One denial of action B
	engine.Enforce(PolicyInput{Action: "shell.exec", Command: "chmod 777 /etc/passwd"}, verdict)

	// Neither should have halted
	if engine.Halted() {
		t.Error("different actions should not share retry budget")
	}
}

func assertAuditRecordExists(t *testing.T, path string, expectedDecision string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read audit file: %v", err)
	}

	var record AuditRecord
	if err := json.Unmarshal(data[:len(data)-1], &record); err != nil { // trim trailing newline
		// Try line-by-line for multi-record files
		lines := splitLines(data)
		if len(lines) == 0 {
			t.Fatal("audit file is empty")
		}
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &record); err != nil {
			t.Fatalf("failed to parse last audit record: %v", err)
		}
	}

	if record.Decision != expectedDecision {
		t.Errorf("expected decision %s in audit, got %s", expectedDecision, record.Decision)
	}
	if record.Event != "policy.evaluated" {
		t.Errorf("expected event policy.evaluated, got %s", record.Event)
	}
}

func splitLines(data []byte) []string {
	var lines []string
	start := 0
	for i, b := range data {
		if b == '\n' {
			if i > start {
				lines = append(lines, string(data[start:i]))
			}
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, string(data[start:]))
	}
	return lines
}
