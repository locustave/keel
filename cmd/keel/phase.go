package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"keel/internal/session"
	"keel/internal/snapshot"
)

var phaseCmd = &cobra.Command{
	Use:   "phase",
	Short: "Emit phase lifecycle events to the active session ledger",
}

var phaseStartCmd = &cobra.Command{
	Use:   "start <N>",
	Short: "Emit a phase_started event for phase N",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		phase, err := strconv.Atoi(args[0])
		if err != nil || phase < 0 {
			return fmt.Errorf("phase must be a non-negative integer")
		}
		repo, _ := cmd.Flags().GetString("repo")

		// Capture pre-phase file manifest for rollback.
		manifest, err := snapshot.Capture(repo, phase, "pre")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not capture pre-phase manifest: %v\n", err)
		} else {
			if err := snapshot.Write(repo, manifest); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not write pre-phase manifest: %v\n", err)
			} else {
				fmt.Fprintf(os.Stdout, "Manifest: .agent/snapshots/phase_%d.pre.manifest.json (%d files)\n", phase, len(manifest.Files))
			}
		}

		// Save git SHA for selective stash at phase close.
		if err := snapshot.SavePreSHA(repo, phase); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not save pre-phase git SHA: %v\n", err)
		}

		m := session.NewManager(repo)
		sess := m.EnsureSession(session.CommandUser{UserID: "agent", Name: "agent"}, session.UnknownImplementer)
		if sess == nil {
			return nil // tracking disabled — fail open
		}
		phaseID := fmt.Sprintf("phase_%d", phase)
		eid := sess.WriteEvent(
			session.EvtPhaseStarted,
			session.HarnessCLIActor,
			map[string]interface{}{"phase": phase},
			session.WithPhase(phaseID),
		)
		if eid != "" {
			fmt.Fprintln(os.Stdout, eid)
		}

		// Write start.json into the session's phase directory.
		writePhaseStart(sess, phase)

		// Generate runbook from phase definition.
		generateRunbook(repo, phase)

		return nil
	},
}

var phaseCompleteCmd = &cobra.Command{
	Use:   "complete <N>",
	Short: "Emit a phase_completed event for phase N",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		phase, err := strconv.Atoi(args[0])
		if err != nil || phase < 0 {
			return fmt.Errorf("phase must be a non-negative integer")
		}
		repo, _ := cmd.Flags().GetString("repo")

		m := session.NewManager(repo)
		sess := m.EnsureSession(session.CommandUser{UserID: "agent", Name: "agent"}, session.UnknownImplementer)
		if sess == nil {
			return nil
		}
		eid := sess.WriteEvent(
			session.EvtPhaseCompleted,
			session.HarnessCLIActor,
			map[string]interface{}{"phase": phase},
			session.WithPhase(fmt.Sprintf("phase_%d", phase)),
		)
		if eid != "" {
			fmt.Fprintln(os.Stdout, eid)
		}
		return nil
	},
}

var phaseFailedCmd = &cobra.Command{
	Use:   "failed <N>",
	Short: "Emit a phase_failed event for phase N",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		phase, err := strconv.Atoi(args[0])
		if err != nil || phase < 0 {
			return fmt.Errorf("phase must be a non-negative integer")
		}
		repo, _ := cmd.Flags().GetString("repo")
		reason, _ := cmd.Flags().GetString("reason")

		m := session.NewManager(repo)
		sess := m.EnsureSession(session.CommandUser{UserID: "agent", Name: "agent"}, session.UnknownImplementer)
		if sess == nil {
			return nil
		}
		eid := sess.WriteEvent(
			session.EvtPhaseFailed,
			session.HarnessCLIActor,
			map[string]interface{}{"phase": phase, "reason": reason},
			session.WithPhase(fmt.Sprintf("phase_%d", phase)),
		)
		if eid != "" {
			fmt.Fprintln(os.Stdout, eid)
		}
		return nil
	},
}

func init() {
	for _, sub := range []*cobra.Command{phaseStartCmd, phaseCompleteCmd, phaseFailedCmd} {
		sub.Flags().String("repo", ".", "Path to repository root")
	}
	phaseFailedCmd.Flags().String("reason", "", "Reason for failure (optional)")
	phaseCmd.AddCommand(phaseStartCmd, phaseCompleteCmd, phaseFailedCmd)
	rootCmd.AddCommand(phaseCmd)
}

// writePhaseStart writes a start.json into the session's per-phase directory.
func writePhaseStart(sess *session.Session, phase int) {
	if sess == nil {
		return
	}
	phaseDir := sess.PhaseDir(fmt.Sprintf("phase_%d", phase))
	startData := map[string]interface{}{
		"phase":      phase,
		"started_at": time.Now().UTC().Truncate(time.Second).Format(time.RFC3339),
		"session_id": sess.ID,
	}
	data, err := json.MarshalIndent(startData, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(filepath.Join(phaseDir, "start.json"), append(data, '\n'), 0o644)
}

// generateRunbook reads docs/phases/phase_N.md and writes an operational
// runbook to .agent/runbooks/phase_N_runbook.md.
func generateRunbook(repo string, phase int) {
	if repo == "" {
		repo = "."
	}
	absRepo, err := filepath.Abs(repo)
	if err != nil {
		return
	}

	phasePath := filepath.Join(absRepo, "docs", "phases", fmt.Sprintf("phase_%d.md", phase))
	src, err := os.ReadFile(phasePath)
	if err != nil {
		return // no phase file — skip silently
	}

	runbooksDir := filepath.Join(absRepo, ".agent", "runbooks")
	os.MkdirAll(runbooksDir, 0o755)

	content := string(src)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Runbook — Phase %d\n\n", phase))
	b.WriteString(fmt.Sprintf("Generated: %s\n\n", time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("Source: `docs/phases/phase_%d.md`\n\n", phase))
	b.WriteString("---\n\n")

	// Extract sections from the phase definition.
	sections := extractSections(content)

	if obj, ok := sections["Objective"]; ok {
		b.WriteString("## Objective\n\n")
		b.WriteString(strings.TrimSpace(obj) + "\n\n")
	}

	if tasks, ok := sections["Tasks"]; ok {
		b.WriteString("## Checklist\n\n")
		// Convert numbered items to checkbox format.
		for _, line := range strings.Split(tasks, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			// Strip leading "N. " or "- " and convert to checkbox
			item := trimmed
			if len(item) > 2 && item[0] >= '0' && item[0] <= '9' {
				if idx := strings.Index(item, ". "); idx != -1 && idx < 4 {
					item = item[idx+2:]
				}
			}
			item = strings.TrimPrefix(item, "- ")
			b.WriteString(fmt.Sprintf("- [ ] %s\n", item))
		}
		b.WriteString("\n")
	}

	if ec, ok := sections["Exit Criteria"]; ok {
		b.WriteString("## Exit Criteria\n\n")
		for _, line := range strings.Split(ec, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			item := strings.TrimPrefix(trimmed, "- ")
			b.WriteString(fmt.Sprintf("- [ ] %s\n", item))
		}
		b.WriteString("\n")
	}

	if inputs, ok := sections["Inputs"]; ok {
		b.WriteString("## Reference Inputs\n\n")
		b.WriteString(strings.TrimSpace(inputs) + "\n\n")
	}

	if outputs, ok := sections["Required Outputs"]; ok {
		b.WriteString("## Expected Outputs\n\n")
		b.WriteString(strings.TrimSpace(outputs) + "\n\n")
	}

	if oos, ok := sections["Out of Scope"]; ok {
		b.WriteString("## Out of Scope\n\n")
		b.WriteString(strings.TrimSpace(oos) + "\n\n")
	}

	runbookPath := filepath.Join(runbooksDir, fmt.Sprintf("phase_%d_runbook.md", phase))
	os.WriteFile(runbookPath, []byte(b.String()), 0o644)
	fmt.Fprintf(os.Stdout, "Runbook: .agent/runbooks/phase_%d_runbook.md\n", phase)
}

// extractSections parses a markdown file into a map of section name → content.
// Sections are identified by ## headings.
func extractSections(content string) map[string]string {
	sections := make(map[string]string)
	lines := strings.Split(content, "\n")
	var currentSection string
	var sectionLines []string

	flush := func() {
		if currentSection != "" {
			sections[currentSection] = strings.Join(sectionLines, "\n")
		}
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			flush()
			currentSection = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			sectionLines = nil
		} else if currentSection != "" {
			sectionLines = append(sectionLines, line)
		}
	}
	flush()
	return sections
}
