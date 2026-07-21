package main

import "testing"

func TestExtractTechStack_Present(t *testing.T) {
	content := `# Agent Rules

## Identity
Some identity text.

## Tech Stack

| Dimension | Decision |
|-----------|----------|
| Language  | Go       |
| Database  | Postgres |

## Stop Conditions
Stop and report.
`

	result := extractTechStack(content)
	if result == "" {
		t.Fatal("expected tech stack section to be extracted")
	}
	if result[:len("## Tech Stack")] != "## Tech Stack" {
		t.Error("result should start with ## Tech Stack")
	}
	if len(result) > 0 && result[len(result)-1] == '\n' && containsString(result, "## Stop Conditions") {
		t.Error("result should not include next section")
	}
}

func TestExtractTechStack_Missing(t *testing.T) {
	content := `# Agent Rules

## Identity
Some identity text.

## Stop Conditions
Stop and report.
`

	result := extractTechStack(content)
	if result != "" {
		t.Errorf("expected empty string for missing tech stack, got %q", result)
	}
}

func TestExtractTechStack_LastSection(t *testing.T) {
	content := `# Agent Rules

## Tech Stack

| Dimension | Decision |
|-----------|----------|
| Language  | Go       |
`

	result := extractTechStack(content)
	if result == "" {
		t.Fatal("expected tech stack section")
	}
	if result[:len("## Tech Stack")] != "## Tech Stack" {
		t.Error("should start with ## Tech Stack")
	}
}

func TestReplaceTechStack_Present(t *testing.T) {
	newContent := `# Agent Rules

## Tech Stack

| Dimension | Decision |
|-----------|----------|
| Language  | —        |

## Stop Conditions
Stop.
`

	preserved := `## Tech Stack

| Dimension | Decision |
|-----------|----------|
| Language  | Go       |
| Database  | Postgres |
`

	result := replaceTechStack(newContent, preserved)
	if !containsString(result, "Go") {
		t.Error("expected preserved tech stack with Go")
	}
	if !containsString(result, "Postgres") {
		t.Error("expected preserved tech stack with Postgres")
	}
	if !containsString(result, "## Stop Conditions") {
		t.Error("expected Stop Conditions section to remain")
	}
	if containsString(result, "| Language  | —") {
		t.Error("should not contain the placeholder tech stack")
	}
}

func TestReplaceTechStack_Missing(t *testing.T) {
	newContent := `# Agent Rules

## Identity
Some text.
`

	result := replaceTechStack(newContent, "## Tech Stack\nGo")
	if result != newContent {
		t.Error("should return content unchanged when no Tech Stack section exists")
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && func() bool {
		for i := 0; i <= len(s)-len(substr); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	}()
}
