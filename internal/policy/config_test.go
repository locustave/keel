package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_Default(t *testing.T) {
	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Bundle != "none" {
		t.Errorf("expected default bundle 'none', got %s", cfg.Bundle)
	}
	if cfg.ApprovalTimeout != "5m" {
		t.Errorf("expected default timeout '5m', got %s", cfg.ApprovalTimeout)
	}
	if cfg.MaxDeniedRetries != 3 {
		t.Errorf("expected default max retries 3, got %d", cfg.MaxDeniedRetries)
	}
}

func TestLoadConfig_FromFile(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	content := `policy:
  bundle: active
  approval_timeout: 10m
  max_denied_retries: 5
  custom_bundles:
    - /opt/policies
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Bundle != "active" {
		t.Errorf("expected bundle 'active', got %s", cfg.Bundle)
	}
	if cfg.ApprovalTimeout != "10m" {
		t.Errorf("expected timeout '10m', got %s", cfg.ApprovalTimeout)
	}
	if cfg.MaxDeniedRetries != 5 {
		t.Errorf("expected max retries 5, got %d", cfg.MaxDeniedRetries)
	}
	if len(cfg.CustomBundles) != 1 || cfg.CustomBundles[0] != "/opt/policies" {
		t.Errorf("expected custom bundles [/opt/policies], got %v", cfg.CustomBundles)
	}
}

func TestLoadConfig_MissingFile(t *testing.T) {
	cfg, err := LoadConfig("/nonexistent/config.yaml")
	if err != nil {
		t.Fatalf("missing file should return defaults, got error: %v", err)
	}
	if cfg.Bundle != "none" {
		t.Errorf("expected default bundle 'none', got %s", cfg.Bundle)
	}
}

func TestLoadConfig_PartialConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	content := `policy:
  bundle: lite
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Bundle != "lite" {
		t.Errorf("expected bundle 'lite', got %s", cfg.Bundle)
	}
	if cfg.ApprovalTimeout != "5m" {
		t.Errorf("expected default timeout '5m', got %s", cfg.ApprovalTimeout)
	}
	if cfg.MaxDeniedRetries != 3 {
		t.Errorf("expected default max retries 3, got %d", cfg.MaxDeniedRetries)
	}
}
