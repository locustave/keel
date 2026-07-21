package session

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestOrDash_Empty(t *testing.T) {
	if orDash("") != "-" {
		t.Error("expected dash for empty string")
	}
}

func TestOrDash_NonEmpty(t *testing.T) {
	if orDash("hello") != "hello" {
		t.Error("expected value returned as-is")
	}
}

func TestSessionDuration_Valid(t *testing.T) {
	result := sessionDuration("2026-07-14T01:00:00Z", "2026-07-14T01:05:30Z")
	if result != "5m30s" {
		t.Errorf("expected 5m30s, got %s", result)
	}
}

func TestSessionDuration_InvalidStart(t *testing.T) {
	result := sessionDuration("not-a-date", "2026-07-14T01:00:00Z")
	if result != "" {
		t.Errorf("expected empty string for invalid start, got %s", result)
	}
}

func TestSessionDuration_InvalidEnd(t *testing.T) {
	result := sessionDuration("2026-07-14T01:00:00Z", "bad")
	if result != "" {
		t.Errorf("expected empty string for invalid end, got %s", result)
	}
}

func TestSortedMap_ByValueDescending(t *testing.T) {
	m := map[string]int{
		"alpha": 5,
		"beta":  10,
		"gamma": 3,
	}
	result := sortedMap(m)
	if len(result) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(result))
	}
	if result[0].key != "beta" || result[0].val != 10 {
		t.Errorf("expected beta:10 first, got %s:%d", result[0].key, result[0].val)
	}
	if result[1].key != "alpha" || result[1].val != 5 {
		t.Errorf("expected alpha:5 second, got %s:%d", result[1].key, result[1].val)
	}
	if result[2].key != "gamma" || result[2].val != 3 {
		t.Errorf("expected gamma:3 third, got %s:%d", result[2].key, result[2].val)
	}
}

func TestSortedMap_TieBreaksAlphabetically(t *testing.T) {
	m := map[string]int{
		"zebra": 5,
		"apple": 5,
	}
	result := sortedMap(m)
	if result[0].key != "apple" {
		t.Errorf("expected alphabetical tie-break, got %s first", result[0].key)
	}
}

func TestSortedMap_Empty(t *testing.T) {
	result := sortedMap(map[string]int{})
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d", len(result))
	}
}

func TestFindCurrentSessionDir_NoFile(t *testing.T) {
	repo := t.TempDir()
	_, err := FindCurrentSessionDir(repo)
	if err == nil {
		t.Error("expected error when no current-session file exists")
	}
}

func TestFindCurrentSessionDir_EmptyID(t *testing.T) {
	repo := t.TempDir()
	dir := filepath.Join(repo, ".agent", "keel")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "current-session"), []byte("  \n"), 0o644)

	_, err := FindCurrentSessionDir(repo)
	if err == nil {
		t.Error("expected error for empty session ID")
	}
}

func TestFindCurrentSessionDir_MissingDir(t *testing.T) {
	repo := t.TempDir()
	dir := filepath.Join(repo, ".agent", "keel")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "current-session"), []byte("sess-123\n"), 0o644)

	_, err := FindCurrentSessionDir(repo)
	if err == nil {
		t.Error("expected error when session directory doesn't exist")
	}
}

func TestFindCurrentSessionDir_Valid(t *testing.T) {
	repo := t.TempDir()
	keelDir := filepath.Join(repo, ".agent", "keel")
	sessDir := filepath.Join(repo, ".agent", "sessions", "sess-123")
	os.MkdirAll(keelDir, 0o755)
	os.MkdirAll(sessDir, 0o755)
	os.WriteFile(filepath.Join(keelDir, "current-session"), []byte("sess-123\n"), 0o644)

	result, err := FindCurrentSessionDir(repo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != sessDir {
		t.Errorf("expected %s, got %s", sessDir, result)
	}
}

func TestDebugReport(t *testing.T) {
	sessDir := t.TempDir()
	events := `{"event_type":"debug_started","timestamp":"2026-07-14T01:00:00Z"}
{"event_type":"debug_completed","timestamp":"2026-07-14T01:01:00Z"}
{"event_type":"debug_started","timestamp":"2026-07-14T01:02:00Z"}
`
	os.WriteFile(filepath.Join(sessDir, "events.jsonl"), []byte(events), 0o644)

	var buf bytes.Buffer
	err := DebugReport(sessDir, &buf)
	if err != nil {
		t.Fatalf("DebugReport: %v", err)
	}

	output := buf.String()
	if !strings_contains(output, "Debug loops started   : 2") {
		t.Error("expected 2 debug loops started")
	}
	if !strings_contains(output, "Debug loops completed : 1") {
		t.Error("expected 1 debug loop completed")
	}
	if !strings_contains(output, "Still in progress     : 1") {
		t.Error("expected 1 still in progress")
	}
}

func TestToolReport(t *testing.T) {
	sessDir := t.TempDir()
	events := `{"event_type":"tool_call_completed","timestamp":"2026-07-14T01:00:00Z","tool_name":"Bash"}
{"event_type":"tool_call_completed","timestamp":"2026-07-14T01:00:01Z","tool_name":"Bash"}
{"event_type":"tool_call_failed","timestamp":"2026-07-14T01:00:02Z","tool_name":"Read"}
{"event_type":"tool_call_completed","timestamp":"2026-07-14T01:00:03Z","tool_name":"Write"}
`
	os.WriteFile(filepath.Join(sessDir, "events.jsonl"), []byte(events), 0o644)

	var buf bytes.Buffer
	err := ToolReport(sessDir, &buf)
	if err != nil {
		t.Fatalf("ToolReport: %v", err)
	}

	output := buf.String()
	if !strings_contains(output, "Bash") {
		t.Error("expected Bash in output")
	}
	if !strings_contains(output, "Read") {
		t.Error("expected Read in output")
	}
}

func TestToolReport_NoEvents(t *testing.T) {
	sessDir := t.TempDir()
	os.WriteFile(filepath.Join(sessDir, "events.jsonl"), []byte(""), 0o644)

	var buf bytes.Buffer
	err := ToolReport(sessDir, &buf)
	if err != nil {
		t.Fatalf("ToolReport: %v", err)
	}
}

func TestTokenReport_NoGrouping(t *testing.T) {
	sessDir := t.TempDir()
	os.WriteFile(filepath.Join(sessDir, "events.jsonl"), []byte(""), 0o644)

	var buf bytes.Buffer
	err := TokenReport(sessDir, "", &buf)
	if err != nil {
		t.Fatalf("TokenReport: %v", err)
	}
	if !strings_contains(buf.String(), "Token Usage Report") {
		t.Error("expected header")
	}
}

// strings_contains avoids importing strings just for Contains
func strings_contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
