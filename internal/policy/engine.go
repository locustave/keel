package policy

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/open-policy-agent/opa/v1/rego"

	"keel/internal/policy/builtin"
)

// Verdict is the OPA evaluation result.
type Verdict struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// AuditRecord represents a policy evaluation event in the audit log.
type AuditRecord struct {
	Event     string   `json:"event"`
	Timestamp string   `json:"timestamp"`
	Action    string   `json:"action"`
	Command   string   `json:"command,omitempty"`
	Targets   []string `json:"targets,omitempty"`
	Decision  string   `json:"decision"`
	Reason    string   `json:"reason"`
	Actor     string   `json:"actor,omitempty"`
	SessionID string   `json:"session_id,omitempty"`
	Phase     int      `json:"phase,omitempty"`
	Bundle    string   `json:"policy_bundle,omitempty"`
}

// Engine loads Rego policies and evaluates actions.
type Engine struct {
	preparedQuery rego.PreparedEvalQuery
	config        PolicyConfig
	retryTracker  map[string]int
	hasPolicies   bool
	halted        bool
	auditPath     string
}

// NewEngine creates a policy engine from the given config.
func NewEngine(cfg PolicyConfig) (*Engine, error) {
	paths := collectPolicyPaths(cfg)
	bundleRego := builtin.BundleRego(cfg.Bundle)

	if len(paths) == 0 && bundleRego == "" {
		return &Engine{
			config:       cfg,
			retryTracker: make(map[string]int),
			hasPolicies:  false,
		}, nil
	}

	opts := []func(*rego.Rego){
		rego.Query("data.keel.decision"),
	}

	if bundleRego != "" {
		opts = append(opts, rego.Module(cfg.Bundle+".rego", bundleRego))
	}

	if len(paths) > 0 {
		opts = append(opts, rego.Load(paths, nil))
	}

	query, err := rego.New(opts...).PrepareForEval(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to prepare policy engine: %w", err)
	}

	return &Engine{
		preparedQuery: query,
		config:        cfg,
		retryTracker:  make(map[string]int),
		hasPolicies:   true,
	}, nil
}

// Evaluate runs the policy engine against the given input and returns a verdict.
func (e *Engine) Evaluate(input PolicyInput) (Verdict, error) {
	if !e.hasPolicies {
		return Verdict{Decision: "allow", Reason: "no policies loaded"}, nil
	}

	results, err := e.preparedQuery.Eval(
		context.Background(),
		rego.EvalInput(input),
	)
	if err != nil {
		return Verdict{}, fmt.Errorf("policy evaluation failed: %w", err)
	}

	if len(results) == 0 || len(results[0].Expressions) == 0 {
		return Verdict{Decision: "allow", Reason: "no policy matched"}, nil
	}

	return parseVerdict(results[0].Expressions[0].Value)
}

// SetAuditPath sets the file path for audit log output.
func (e *Engine) SetAuditPath(path string) {
	e.auditPath = path
}

// Halted returns true if the engine has been halted due to exceeding the retry budget.
func (e *Engine) Halted() bool {
	return e.halted
}

// Enforce applies the verdict, handles retries, and writes an audit record.
// Returns 0 for allow, 1 for deny/rejected.
func (e *Engine) Enforce(input PolicyInput, v Verdict) int {
	e.appendAudit(input, v)

	switch v.Decision {
	case "allow":
		return 0

	case "deny":
		hash := hashAction(input)
		e.retryTracker[hash]++
		if e.retryTracker[hash] >= e.config.MaxDeniedRetries {
			e.halted = true
		}
		return 1

	case "require_approval":
		return 1 // caller handles approval flow

	default:
		return 1
	}
}

func hashAction(input PolicyInput) string {
	h := sha256.New()
	h.Write([]byte(input.Action + "|" + input.Command))
	return fmt.Sprintf("%x", h.Sum(nil))[:16]
}

func (e *Engine) appendAudit(input PolicyInput, v Verdict) {
	if e.auditPath == "" {
		return
	}

	record := AuditRecord{
		Event:     "policy.evaluated",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Action:    input.Action,
		Command:   input.Command,
		Targets:   input.Targets,
		Decision:  v.Decision,
		Reason:    v.Reason,
		Actor:     input.Actor,
		SessionID: input.SessionID,
		Phase:     input.Phase,
		Bundle:    e.config.Bundle,
	}

	data, err := json.Marshal(record)
	if err != nil {
		return
	}
	data = append(data, '\n')

	f, err := os.OpenFile(e.auditPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
}

func parseVerdict(value interface{}) (Verdict, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return Verdict{}, fmt.Errorf("failed to marshal verdict: %w", err)
	}

	var v Verdict
	if err := json.Unmarshal(raw, &v); err != nil {
		return Verdict{}, fmt.Errorf("failed to parse verdict: %w", err)
	}

	return v, nil
}
