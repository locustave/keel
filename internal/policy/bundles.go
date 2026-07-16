package policy

import (
	"os"
	"path/filepath"
)

// collectPolicyPaths returns all Rego policy directories in evaluation order:
// 1. Built-in bundle (embedded in binary) - handled separately in Phase 2
// 2. Global user policies (~/.config/keel/policies/)
// 3. Custom bundle locations from config
// 4. Project policies (.keel/policies/) - highest priority
func collectPolicyPaths(cfg PolicyConfig) []string {
	var paths []string

	// Global user policies
	home, err := os.UserHomeDir()
	if err == nil {
		globalDir := filepath.Join(home, ".config", "keel", "policies")
		if dirExists(globalDir) {
			paths = append(paths, globalDir)
		}
	}

	// Custom bundle locations
	for _, dir := range cfg.CustomBundles {
		if dirExists(dir) {
			paths = append(paths, dir)
		}
	}

	// Project policies (highest priority)
	projectDir := ".keel/policies"
	if dirExists(projectDir) {
		paths = append(paths, projectDir)
	}

	return paths
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
