package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhaseStart_WritesStartJSON(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// keel phase start needs a session — tracking is enabled by default
	cmd := exec.Command(bin, "phase", "start", "1", "--repo", dir)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("phase start failed: %v\n%s", err, out)
	}

	// Find the session directory
	sessDir := findSessionDir(t, dir)
	if sessDir == "" {
		t.Fatal("no session directory created")
	}

	// Check start.json exists in phase directory
	startPath := filepath.Join(sessDir, "phases", "phase_1", "start.json")
	data, err := os.ReadFile(startPath)
	if err != nil {
		t.Fatalf("start.json not created: %v", err)
	}

	var startData map[string]interface{}
	if err := json.Unmarshal(data, &startData); err != nil {
		t.Fatalf("invalid start.json: %v", err)
	}
	if startData["phase"] != float64(1) {
		t.Errorf("start.json phase = %v, want 1", startData["phase"])
	}
	if _, ok := startData["started_at"]; !ok {
		t.Error("start.json missing started_at")
	}
}

func TestPhaseClose_WritesGateAndEventsToSessionDir(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// Set up minimal repo structure for gate close
	for _, sub := range []string{".agent/phase_gates", ".agent/snapshots", "docs/build-ledger", "docs/audit"} {
		os.MkdirAll(filepath.Join(dir, sub), 0o755)
	}

	// Start phase first (creates session + phase start event)
	cmd := exec.Command(bin, "phase", "start", "1", "--repo", dir)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("phase start failed: %v\n%s", err, out)
	}

	// Close the phase
	cmd = exec.Command(bin, "phase", "close", "1", "--repo", dir,
		"--summary", "test phase",
		"--criteria-json", `[{"criterion":"tests pass","passed":true}]`)
	cmd.Dir = dir
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("phase close failed: %v\n%s", err, out)
	}

	sessDir := findSessionDir(t, dir)
	if sessDir == "" {
		t.Fatal("no session directory found")
	}

	// Check gate.json exists in phase directory
	gatePath := filepath.Join(sessDir, "phases", "phase_1", "gate.json")
	gateData, err := os.ReadFile(gatePath)
	if err != nil {
		t.Fatalf("gate.json not created in phase dir: %v", err)
	}
	var gate map[string]interface{}
	if err := json.Unmarshal(gateData, &gate); err != nil {
		t.Fatalf("invalid gate.json: %v", err)
	}
	if gate["status"] != "passed" {
		t.Errorf("gate status = %v, want passed", gate["status"])
	}

	// Check events.jsonl exists in phase directory with phase-filtered events
	eventsPath := filepath.Join(sessDir, "phases", "phase_1", "events.jsonl")
	eventsData, err := os.ReadFile(eventsPath)
	if err != nil {
		t.Fatalf("events.jsonl not created in phase dir: %v", err)
	}
	eventsContent := string(eventsData)
	if !strings.Contains(eventsContent, "phase_started") {
		t.Error("phase events.jsonl missing phase_started event")
	}
	if !strings.Contains(eventsContent, "phase_completed") {
		t.Error("phase events.jsonl missing phase_completed event")
	}
}

func TestPhaseClose_WritesGateArtifact(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	for _, sub := range []string{".agent/phase_gates", ".agent/snapshots", "docs/build-ledger", "docs/audit"} {
		os.MkdirAll(filepath.Join(dir, sub), 0o755)
	}

	cmd := exec.Command(bin, "phase", "start", "1", "--repo", dir)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("phase start failed: %v\n%s", err, out)
	}

	cmd = exec.Command(bin, "phase", "close", "1", "--repo", dir,
		"--criteria-json", `[{"criterion":"ok","passed":true}]`)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("phase close failed: %v\n%s", err, out)
	}

	sessDir := findSessionDir(t, dir)
	if sessDir == "" {
		t.Fatal("no session directory found")
	}

	// Check artifact was written
	artifactPath := filepath.Join(sessDir, "artifacts", "phase_1_gate.json")
	if _, err := os.Stat(artifactPath); err != nil {
		t.Fatalf("gate artifact not created: %v", err)
	}
}

func TestPhaseClose_AllPhasesComplete_EndsSession(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	for _, sub := range []string{".agent/phase_gates", ".agent/snapshots", "docs/build-ledger", "docs/audit"} {
		os.MkdirAll(filepath.Join(dir, sub), 0o755)
	}

	// Write a BUILD_MANIFEST with just phase 1
	os.WriteFile(filepath.Join(dir, "BUILD_MANIFEST.yaml"), []byte("phases:\n- phase: 1\n  name: Only Phase\n"), 0o644)

	cmd := exec.Command(bin, "phase", "start", "1", "--repo", dir)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("phase start failed: %v\n%s", err, out)
	}

	cmd = exec.Command(bin, "phase", "close", "1", "--repo", dir,
		"--criteria-json", `[{"criterion":"ok","passed":true}]`)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("phase close failed: %v\n%s", err, out)
	}

	if !strings.Contains(string(out), "Session:  closed") {
		t.Errorf("expected session closed message, got:\n%s", out)
	}

	// Verify current-session pointer is cleared
	pointerPath := filepath.Join(dir, ".agent", "keel", "current-session")
	data, err := os.ReadFile(pointerPath)
	if err != nil {
		t.Fatalf("current-session file missing: %v", err)
	}
	if strings.TrimSpace(string(data)) != "" {
		t.Errorf("current-session pointer not cleared, got: %q", strings.TrimSpace(string(data)))
	}

	// Verify session.json has status=completed
	sessDir := findSessionDir(t, dir)
	if sessDir == "" {
		t.Fatal("no session directory found")
	}
	metaData, err := os.ReadFile(filepath.Join(sessDir, "session.json"))
	if err != nil {
		t.Fatalf("session.json missing: %v", err)
	}
	var meta map[string]interface{}
	json.Unmarshal(metaData, &meta)
	if meta["status"] != "completed" {
		t.Errorf("session status = %v, want completed", meta["status"])
	}
}

func TestPhaseStart_GeneratesRunbook(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// Create a phase definition file
	os.MkdirAll(filepath.Join(dir, "docs", "phases"), 0o755)
	phaseContent := `# Phase 1 — Core API

## Objective

Build the core REST API with CRUD endpoints.

## Inputs

- docs/PRD.md
- docs/TDD.md

## Required Outputs

- internal/api/handler.go
- internal/api/routes.go

## Tasks

1. Create handler.go with CRUD handlers
2. Create routes.go with route registration
3. Write unit tests for all handlers

## Exit Criteria

- go test ./internal/api/... passes
- All CRUD endpoints respond correctly

## Out of Scope

- Authentication
- Rate limiting
`
	os.WriteFile(filepath.Join(dir, "docs", "phases", "phase_1.md"), []byte(phaseContent), 0o644)

	cmd := exec.Command(bin, "phase", "start", "1", "--repo", dir)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("phase start failed: %v\n%s", err, out)
	}

	if !strings.Contains(string(out), "Runbook:") {
		t.Errorf("expected Runbook output line, got:\n%s", out)
	}

	// Verify runbook was created
	runbookPath := filepath.Join(dir, ".agent", "runbooks", "phase_1_runbook.md")
	data, err := os.ReadFile(runbookPath)
	if err != nil {
		t.Fatalf("runbook not created: %v", err)
	}
	content := string(data)

	checks := []string{
		"# Runbook — Phase 1",
		"## Objective",
		"Build the core REST API",
		"## Checklist",
		"- [ ] Create handler.go",
		"- [ ] Create routes.go",
		"- [ ] Write unit tests",
		"## Exit Criteria",
		"- [ ] go test ./internal/api/... passes",
		"## Reference Inputs",
		"## Expected Outputs",
		"## Out of Scope",
	}
	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Errorf("runbook missing %q, got:\n%s", check, content)
		}
	}
}

func TestPhaseStart_NoPhaseFile_SkipsRunbook(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// No docs/phases/phase_1.md — runbook generation should skip silently
	cmd := exec.Command(bin, "phase", "start", "1", "--repo", dir)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("phase start failed: %v\n%s", err, out)
	}

	// Should not contain Runbook output
	if strings.Contains(string(out), "Runbook:") {
		t.Error("expected no runbook output when phase file missing")
	}

	// Runbook file should not exist
	runbookPath := filepath.Join(dir, ".agent", "runbooks", "phase_1_runbook.md")
	if _, err := os.Stat(runbookPath); err == nil {
		t.Error("runbook should not be created when phase file is missing")
	}
}

// findSessionDir returns the path to the first session directory found.
func findSessionDir(t *testing.T, repo string) string {
	t.Helper()
	sessionsDir := filepath.Join(repo, ".agent", "sessions")
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.IsDir() {
			return filepath.Join(sessionsDir, e.Name())
		}
	}
	return ""
}
