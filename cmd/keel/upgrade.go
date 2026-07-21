package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"keel/internal/assets"
)

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Update harness files to the latest version bundled with this keel binary",
	Long: `Upgrade overwrites the governance harness files (rules, commands, scripts,
slash command adapters) with the versions embedded in this keel binary.

It does NOT touch:
  - docs/PRD.md, docs/TDD.md
  - BUILD_MANIFEST.yaml
  - .agent/ state (gates, sessions, snapshots, audit logs)
  - .keel/config.yaml (policy configuration)
  - docs/phases/ (your generated phase files)
  - agent-rules.md ## Tech Stack section (preserved)

Run this after 'brew upgrade keel' to pick up new command features,
rule changes, and script updates.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, _ := cmd.Flags().GetString("repo")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		repo, err := filepath.Abs(repo)
		if err != nil {
			return fmt.Errorf("cannot resolve repo path: %w", err)
		}

		// Verify this is a keel project.
		if _, err := os.Stat(filepath.Join(repo, "keel", "README.md")); err != nil {
			return fmt.Errorf("not a keel project (keel/README.md not found) — run 'keel init' first")
		}

		templateFS := assets.KeelTemplate()
		templateRoot, err := fs.Sub(templateFS, "assets/keel-template")
		if err != nil {
			return fmt.Errorf("cannot read embedded template: %w", err)
		}

		// Directories to upgrade (overwrite).
		upgradeDirs := []string{
			"keel/commands",
			"keel/rules",
			"keel/hooks",
			"keel/scripts",
			"scripts",
			".claude/commands",
			".codex/commands",
		}

		// Individual files to upgrade.
		upgradeFiles := []string{
			"keel/README.md",
			"keel/skills.md",
			"AGENTS.md",
		}

		var updated []string

		for _, dir := range upgradeDirs {
			// Check if source dir exists in template.
			if _, err := fs.Stat(templateRoot, dir); err != nil {
				continue
			}

			err := fs.WalkDir(templateRoot, dir, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}

				dst := filepath.Join(repo, path)
				srcData, err := fs.ReadFile(templateRoot, path)
				if err != nil {
					return nil
				}

				// Check if file differs.
				dstData, readErr := os.ReadFile(dst)
				if readErr == nil && string(dstData) == string(srcData) {
					return nil // identical, skip
				}

				action := "updated"
				if readErr != nil {
					action = "added"
				}

				if dryRun {
					fmt.Fprintf(os.Stdout, "  would %s: %s\n", action, path)
				} else {
					if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
						return err
					}
					if err := os.WriteFile(dst, srcData, 0o644); err != nil {
						return err
					}
					fmt.Fprintf(os.Stdout, "  %s: %s\n", action, path)
				}
				updated = append(updated, path)
				return nil
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not upgrade %s: %v\n", dir, err)
			}
		}

		for _, name := range upgradeFiles {
			srcData, err := fs.ReadFile(templateRoot, name)
			if err != nil {
				continue
			}

			dst := filepath.Join(repo, name)

			// For agent-rules.md, preserve the Tech Stack section.
			if name == "agent-rules.md" {
				if existingData, err := os.ReadFile(dst); err == nil {
					techStack := extractTechStack(string(existingData))
					if techStack != "" {
						newContent := replaceTechStack(string(srcData), techStack)
						srcData = []byte(newContent)
					}
				}
			}

			dstData, readErr := os.ReadFile(dst)
			if readErr == nil && string(dstData) == string(srcData) {
				continue
			}

			action := "updated"
			if readErr != nil {
				action = "added"
			}

			if dryRun {
				fmt.Fprintf(os.Stdout, "  would %s: %s\n", action, name)
			} else {
				if err := os.WriteFile(dst, srcData, 0o644); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not upgrade %s: %v\n", name, err)
					continue
				}
				fmt.Fprintf(os.Stdout, "  %s: %s\n", action, name)
			}
			updated = append(updated, name)
		}

		if len(updated) == 0 {
			fmt.Fprintln(os.Stdout, "Already up to date.")
		} else if dryRun {
			fmt.Fprintf(os.Stdout, "\n%d file(s) would be updated. Run without --dry-run to apply.\n", len(updated))
		} else {
			fmt.Fprintf(os.Stdout, "\nUpgraded %d file(s) to keel %s.\n", len(updated), version)
		}

		return nil
	},
}

// extractTechStack pulls the ## Tech Stack section from agent-rules.md content.
func extractTechStack(content string) string {
	start := strings.Index(content, "## Tech Stack")
	if start == -1 {
		return ""
	}
	// Find the next ## heading after Tech Stack.
	rest := content[start+len("## Tech Stack"):]
	end := strings.Index(rest, "\n## ")
	if end == -1 {
		return content[start:] // Tech Stack is the last section
	}
	return content[start : start+len("## Tech Stack")+end]
}

// replaceTechStack replaces the ## Tech Stack section in new content with the preserved one.
func replaceTechStack(newContent, preservedSection string) string {
	start := strings.Index(newContent, "## Tech Stack")
	if start == -1 {
		return newContent
	}
	rest := newContent[start+len("## Tech Stack"):]
	end := strings.Index(rest, "\n## ")
	if end == -1 {
		return newContent[:start] + preservedSection
	}
	return newContent[:start] + preservedSection + rest[end:]
}

func init() {
	upgradeCmd.Flags().String("repo", ".", "Path to the target repository")
	upgradeCmd.Flags().Bool("dry-run", false, "Show what would be updated without writing")
	rootCmd.AddCommand(upgradeCmd)
}
