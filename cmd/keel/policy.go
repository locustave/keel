package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/tester"
	"github.com/spf13/cobra"

	"keel/internal/policy"
	"keel/internal/policy/builtin"
)

var policyCmd = &cobra.Command{
	Use:   "policy",
	Short: "Policy enforcement commands",
}

// --- keel policy eval ---

var policyEvalCmd = &cobra.Command{
	Use:   "eval",
	Short: "Evaluate a tool action against loaded policies",
	RunE:  runPolicyEval,
}

var (
	evalTool    string
	evalInput   string
	evalSession string
	evalPhase   int
)

func init() {
	policyEvalCmd.Flags().StringVar(&evalTool, "tool", "", "Tool name (e.g. Bash, Write, Edit, Read)")
	policyEvalCmd.Flags().StringVar(&evalInput, "input", "", "Tool input as JSON")
	policyEvalCmd.Flags().StringVar(&evalSession, "session", "", "Session ID")
	policyEvalCmd.Flags().IntVar(&evalPhase, "phase", 0, "Phase number")
	policyEvalCmd.MarkFlagRequired("tool")
	policyEvalCmd.MarkFlagRequired("input")

	policyCmd.AddCommand(policyEvalCmd)
	policyCmd.AddCommand(policyTestCmd)
	policyCmd.AddCommand(policyExplainCmd)
	policyCmd.AddCommand(policyBundleCmd)

	rootCmd.AddCommand(policyCmd)
}

func runPolicyEval(cmd *cobra.Command, args []string) error {
	cfg, err := policy.LoadConfig(findConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	engine, err := policy.NewEngine(cfg)
	if err != nil {
		return fmt.Errorf("failed to create engine: %w", err)
	}

	ctx := policy.PhaseContext{
		Phase:     evalPhase,
		SessionID: evalSession,
		ActorType: "agent",
	}

	normalized := policy.Normalize(evalTool, json.RawMessage(evalInput), ctx)

	verdict, err := engine.Evaluate(normalized)
	if err != nil {
		return fmt.Errorf("evaluation failed: %w", err)
	}

	engine.SetAuditPath(filepath.Join(".agent", "audit.jsonl"))
	exitCode := engine.Enforce(normalized, verdict)

	if verdict.Decision != "allow" {
		fmt.Fprintf(os.Stderr, "POLICY %s: %s\n", strings.ToUpper(verdict.Decision), verdict.Reason)
	}

	if exitCode != 0 {
		os.Exit(1)
	}
	return nil
}

// --- keel policy test ---

var policyTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Run Rego unit tests against policies",
	RunE:  runPolicyTest,
}

var testPoliciesDir string

func init() {
	policyTestCmd.Flags().StringVar(&testPoliciesDir, "policies", "", "Directory containing .rego and *_test.rego files")
}

func runPolicyTest(cmd *cobra.Command, args []string) error {
	cfg, err := policy.LoadConfig(findConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	modules := make(map[string]*ast.Module)

	// Load built-in bundle if configured
	if src := builtin.BundleRego(cfg.Bundle); src != "" {
		mod, err := ast.ParseModuleWithOpts(cfg.Bundle+".rego", src, ast.ParserOptions{RegoVersion: ast.RegoV1})
		if err != nil {
			return fmt.Errorf("failed to parse built-in bundle: %w", err)
		}
		modules[cfg.Bundle+".rego"] = mod
	}

	// Load policy and test files from directory
	dir := testPoliciesDir
	if dir == "" {
		dir = ".keel/policies"
	}

	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".rego") {
				src, err := os.ReadFile(filepath.Join(dir, e.Name()))
				if err != nil {
					return fmt.Errorf("failed to read %s: %w", e.Name(), err)
				}
				mod, err := ast.ParseModuleWithOpts(e.Name(), string(src), ast.ParserOptions{RegoVersion: ast.RegoV1})
				if err != nil {
					return fmt.Errorf("failed to parse %s: %w", e.Name(), err)
				}
				modules[e.Name()] = mod
			}
		}
	}

	if len(modules) == 0 {
		fmt.Println("No policy files found to test.")
		return nil
	}

	runner := tester.NewRunner().SetModules(modules)
	ch, errRun := runner.RunTests(context.Background(), nil)
	if errRun != nil {
		return fmt.Errorf("failed to run tests: %w", errRun)
	}

	var passed, failed int
	for result := range ch {
		if result.Fail || result.Error != nil {
			failed++
			if result.Error != nil {
				fmt.Fprintf(os.Stderr, "ERROR %s: %v\n", result.Name, result.Error)
			} else {
				fmt.Fprintf(os.Stderr, "FAIL  %s\n", result.Name)
			}
		} else {
			passed++
			fmt.Printf("PASS  %s\n", result.Name)
		}
	}

	fmt.Printf("\n%d passed, %d failed\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
	return nil
}

// --- keel policy explain ---

var policyExplainCmd = &cobra.Command{
	Use:   "explain",
	Short: "Show why an action would be allowed or denied",
	RunE:  runPolicyExplain,
}

var (
	explainTool  string
	explainInput string
)

func init() {
	policyExplainCmd.Flags().StringVar(&explainTool, "tool", "", "Tool name (e.g. Bash, Write)")
	policyExplainCmd.Flags().StringVar(&explainInput, "input", "", "Tool input as JSON")
	policyExplainCmd.MarkFlagRequired("tool")
	policyExplainCmd.MarkFlagRequired("input")
}

func runPolicyExplain(cmd *cobra.Command, args []string) error {
	cfg, err := policy.LoadConfig(findConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	engine, err := policy.NewEngine(cfg)
	if err != nil {
		return fmt.Errorf("failed to create engine: %w", err)
	}

	ctx := policy.PhaseContext{ActorType: "agent"}
	normalized := policy.Normalize(explainTool, json.RawMessage(explainInput), ctx)

	verdict, err := engine.Evaluate(normalized)
	if err != nil {
		return fmt.Errorf("evaluation failed: %w", err)
	}

	fmt.Printf("Action:   %s\n", normalized.Action)
	if normalized.Command != "" {
		fmt.Printf("Command:  %s\n", normalized.Command)
	}
	if len(normalized.Targets) > 0 {
		fmt.Printf("Targets:  %v\n", normalized.Targets)
	}
	fmt.Printf("Risk:     %s\n", normalized.Risk)
	fmt.Printf("Verdict:  %s\n", verdict.Decision)
	fmt.Printf("Reason:   %s\n", verdict.Reason)
	fmt.Printf("Bundle:   %s\n", cfg.Bundle)

	return nil
}

// --- keel policy bundle ---

var policyBundleCmd = &cobra.Command{
	Use:   "bundle",
	Short: "Manage policy bundles",
}

var policyBundleListCmd = &cobra.Command{
	Use:   "list",
	Short: "Show active bundle and loaded policies",
	RunE:  runPolicyBundleList,
}

var policyBundleSetCmd = &cobra.Command{
	Use:   "set <tier>",
	Short: "Switch the active policy bundle",
	Args:  cobra.ExactArgs(1),
	RunE:  runPolicyBundleSet,
}

func init() {
	policyBundleCmd.AddCommand(policyBundleListCmd)
	policyBundleCmd.AddCommand(policyBundleSetCmd)
}

func runPolicyBundleList(cmd *cobra.Command, args []string) error {
	cfg, err := policy.LoadConfig(findConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Printf("Active bundle: %s\n", cfg.Bundle)
	fmt.Println()
	fmt.Println("Loaded policies (evaluation order):")

	idx := 1
	if src := builtin.BundleRego(cfg.Bundle); src != "" {
		fmt.Printf("  %d. [builtin]  %s.rego\n", idx, cfg.Bundle)
		idx++
	}

	home, _ := os.UserHomeDir()
	globalDir := filepath.Join(home, ".config", "keel", "policies")
	if info, err := os.Stat(globalDir); err == nil && info.IsDir() {
		entries, _ := os.ReadDir(globalDir)
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".rego") && !strings.HasSuffix(e.Name(), "_test.rego") {
				fmt.Printf("  %d. [global]   %s\n", idx, filepath.Join(globalDir, e.Name()))
				idx++
			}
		}
	}

	for _, dir := range cfg.CustomBundles {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".rego") && !strings.HasSuffix(e.Name(), "_test.rego") {
					fmt.Printf("  %d. [custom]  %s\n", idx, filepath.Join(dir, e.Name()))
					idx++
				}
			}
		}
	}

	projectDir := ".keel/policies"
	if info, err := os.Stat(projectDir); err == nil && info.IsDir() {
		entries, _ := os.ReadDir(projectDir)
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".rego") && !strings.HasSuffix(e.Name(), "_test.rego") {
				fmt.Printf("  %d. [project] %s\n", idx, filepath.Join(projectDir, e.Name()))
				idx++
			}
		}
	}

	if idx == 1 {
		fmt.Println("  (none)")
	}

	fmt.Println()
	fmt.Println("Settings:")
	fmt.Printf("  approval_timeout:    %s\n", cfg.ApprovalTimeout)
	fmt.Printf("  max_denied_retries:  %d\n", cfg.MaxDeniedRetries)

	return nil
}

func runPolicyBundleSet(cmd *cobra.Command, args []string) error {
	tier := args[0]
	valid := map[string]bool{"none": true, "lite": true, "active": true, "lockdown": true}
	if !valid[tier] {
		return fmt.Errorf("invalid bundle tier %q; must be one of: none, lite, active, lockdown", tier)
	}

	configPath := findConfigPath()
	if configPath == "" {
		configPath = ".keel/config.yaml"
	}

	// Read existing config or create new
	var content []byte
	if data, err := os.ReadFile(configPath); err == nil {
		content = data
	}

	// Simple YAML update: replace or insert the bundle line
	lines := strings.Split(string(content), "\n")
	var newLines []string
	foundPolicy := false
	foundBundle := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "policy:" {
			foundPolicy = true
		}
		if foundPolicy && strings.HasPrefix(trimmed, "bundle:") {
			newLines = append(newLines, "  bundle: "+tier)
			foundBundle = true
			continue
		}
		newLines = append(newLines, line)
	}

	if !foundPolicy {
		newLines = append(newLines, "policy:")
		newLines = append(newLines, "  bundle: "+tier)
	} else if !foundBundle {
		// Insert bundle after policy: line
		var inserted []string
		for _, line := range newLines {
			inserted = append(inserted, line)
			if strings.TrimSpace(line) == "policy:" {
				inserted = append(inserted, "  bundle: "+tier)
			}
		}
		newLines = inserted
	}

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.WriteFile(configPath, []byte(strings.Join(newLines, "\n")), 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	fmt.Printf("Policy bundle set to: %s\n", tier)
	fmt.Printf("Config updated: %s\n", configPath)
	return nil
}

func findConfigPath() string {
	if _, err := os.Stat(".keel/config.yaml"); err == nil {
		return ".keel/config.yaml"
	}
	return ""
}
