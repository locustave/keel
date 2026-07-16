package policy

import (
	"strings"
	"testing"
	"time"
)

func TestApproval_Accepted(t *testing.T) {
	handler := &ApprovalHandler{
		Timeout: 5 * time.Second,
		Reader:  strings.NewReader("y\n"),
	}

	input := PolicyInput{Action: "git.push", Command: "git push origin main"}
	verdict := Verdict{Decision: "require_approval", Reason: "pushing to main requires approval"}

	approved := handler.Prompt(input, verdict)
	if !approved {
		t.Error("expected approval to be accepted")
	}
}

func TestApproval_Rejected(t *testing.T) {
	handler := &ApprovalHandler{
		Timeout: 5 * time.Second,
		Reader:  strings.NewReader("n\n"),
	}

	input := PolicyInput{Action: "git.push", Command: "git push origin main"}
	verdict := Verdict{Decision: "require_approval", Reason: "pushing to main requires approval"}

	approved := handler.Prompt(input, verdict)
	if approved {
		t.Error("expected approval to be rejected")
	}
}

func TestApproval_EmptyInput_Rejected(t *testing.T) {
	handler := &ApprovalHandler{
		Timeout: 5 * time.Second,
		Reader:  strings.NewReader("\n"),
	}

	input := PolicyInput{Action: "git.push"}
	verdict := Verdict{Decision: "require_approval", Reason: "test"}

	approved := handler.Prompt(input, verdict)
	if approved {
		t.Error("empty input should default to reject")
	}
}

func TestApproval_Timeout(t *testing.T) {
	// Reader that never produces input (blocks forever)
	handler := &ApprovalHandler{
		Timeout: 50 * time.Millisecond,
		Reader:  &blockingReader{},
	}

	input := PolicyInput{Action: "deploy.trigger"}
	verdict := Verdict{Decision: "require_approval", Reason: "deployment requires approval"}

	start := time.Now()
	approved := handler.Prompt(input, verdict)
	elapsed := time.Since(start)

	if approved {
		t.Error("timeout should result in rejection")
	}
	if elapsed < 40*time.Millisecond {
		t.Errorf("returned too quickly (%v), expected ~50ms timeout", elapsed)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("took too long (%v), timeout should be ~50ms", elapsed)
	}
}

func TestApproval_CaseInsensitive(t *testing.T) {
	handler := &ApprovalHandler{
		Timeout: 5 * time.Second,
		Reader:  strings.NewReader("Y\n"),
	}

	input := PolicyInput{Action: "git.push"}
	verdict := Verdict{Decision: "require_approval", Reason: "test"}

	approved := handler.Prompt(input, verdict)
	if !approved {
		t.Error("uppercase Y should be accepted")
	}
}

// blockingReader never returns data, simulating a user that doesn't respond
type blockingReader struct{}

func (b *blockingReader) Read(p []byte) (n int, err error) {
	select {} // block forever
}
