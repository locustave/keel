package prd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindPRDs_NoneFound(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "README.md", "# Hello")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs, got %v", results)
	}
}

func TestFindPRDs_BasicPRD(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "prd.md", "# PRD")

	results := FindPRDs(repo)
	if len(results) != 1 || results[0] != "prd.md" {
		t.Errorf("expected [prd.md], got %v", results)
	}
}

func TestFindPRDs_NestedPRD(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "docs/prd.md", "# PRD")

	results := FindPRDs(repo)
	if len(results) != 1 || results[0] != filepath.Join("docs", "prd.md") {
		t.Errorf("expected [docs/prd.md], got %v", results)
	}
}

func TestFindPRDs_MultiplePRDs(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "prd.md", "# PRD")
	writeFile(t, repo, "docs/prd-v2.md", "# PRD v2")

	results := FindPRDs(repo)
	if len(results) != 2 {
		t.Errorf("expected 2 PRDs, got %v", results)
	}
}

func TestFindPRDs_VariantNames(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "PRD.md", "# PRD")
	writeFile(t, repo, "prd_v2.md", "# PRD v2")
	writeFile(t, repo, "prd-draft.md", "# Draft")

	results := FindPRDs(repo)
	if len(results) != 3 {
		t.Errorf("expected 3 PRDs, got %v", results)
	}
}

func TestFindPRDs_SkipsHiddenDirs(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, ".hidden/prd.md", "# PRD")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs in hidden dir, got %v", results)
	}
}

func TestFindPRDs_SkipsNodeModules(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "node_modules/prd.md", "# PRD")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs in node_modules, got %v", results)
	}
}

func TestFindPRDs_SkipsVendor(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "vendor/prd.md", "# PRD")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs in vendor, got %v", results)
	}
}

func TestFindPRDs_SkipsKeelDir(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "keel/prd.md", "# PRD")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs in keel/, got %v", results)
	}
}

func TestFindPRDs_UnsupportedExtension(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "prd.txt", "# PRD")
	writeFile(t, repo, "prd.yaml", "title: PRD")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs with unsupported extension, got %v", results)
	}
}

func TestFindPRDs_SupportedExtensions(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "prd.md", "# PRD")
	writeFile(t, repo, "prd.html", "<h1>PRD</h1>")

	results := FindPRDs(repo)
	if len(results) != 2 {
		t.Errorf("expected 2 PRDs, got %v", results)
	}
}

func TestFindPRDs_NonPRDFile(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "product.md", "# Product")
	writeFile(t, repo, "spread.md", "# Spread")

	results := FindPRDs(repo)
	if len(results) != 0 {
		t.Errorf("expected no PRDs (non-matching names), got %v", results)
	}
}

func TestPromptSelect_NonInteractive(t *testing.T) {
	prds := []string{"docs/prd.md", "prd-v2.md"}
	var out bytes.Buffer

	// strings.Reader is not *os.File, so isTerminal returns false
	result := PromptSelect(prds, strings.NewReader(""), &out)
	if result != "docs/prd.md" {
		t.Errorf("expected first PRD in non-interactive mode, got %s", result)
	}
}

func TestCopyToDocsPRD_AlreadyInPlace(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "docs/PRD.md", "# PRD")

	err := CopyToDocsPRD(repo, "docs/PRD.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCopyToDocsPRD_CopiesFile(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "prd.md", "# My PRD")

	err := CopyToDocsPRD(repo, "prd.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(repo, "docs", "PRD.md"))
	if err != nil {
		t.Fatalf("docs/PRD.md not created: %v", err)
	}
	if string(data) != "# My PRD" {
		t.Errorf("content mismatch: %s", string(data))
	}
}

func TestCopyToDocsPRD_DoesNotOverwrite(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "docs/PRD.md", "# Existing")
	writeFile(t, repo, "other/prd.md", "# Other")

	err := CopyToDocsPRD(repo, "other/prd.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(repo, "docs", "PRD.md"))
	if string(data) != "# Existing" {
		t.Error("should not have overwritten existing docs/PRD.md")
	}
}

func TestBuildPRD_EmptyInputs(t *testing.T) {
	result := buildPRD("", "", "", "", "")
	if !strings.Contains(result, "Untitled Project") {
		t.Error("expected default project name")
	}
	if !strings.Contains(result, "_TODO:") {
		t.Error("expected TODO placeholders")
	}
}

func TestBuildPRD_WithInputs(t *testing.T) {
	result := buildPRD("MyApp", "A cool app", "fast, reliable", "developers", "auth, api")
	if !strings.Contains(result, "# MyApp") {
		t.Error("expected project name in header")
	}
	if !strings.Contains(result, "A cool app") {
		t.Error("expected description")
	}
	if !strings.Contains(result, "- fast") {
		t.Error("expected goals as list items")
	}
	if !strings.Contains(result, "- auth") {
		t.Error("expected features as list items")
	}
	if !strings.Contains(result, "developers") {
		t.Error("expected audience")
	}
}

func TestPromptCreate_NonInteractive(t *testing.T) {
	repo := t.TempDir()
	var out bytes.Buffer

	_, err := PromptCreate(repo, strings.NewReader(""), &out)
	if err == nil {
		t.Error("expected error in non-interactive mode")
	}
}

func writeFile(t *testing.T, base, rel, content string) {
	t.Helper()
	path := filepath.Join(base, rel)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
