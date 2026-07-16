package policy

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// ApprovalHandler prompts a human for approval with a configurable timeout.
type ApprovalHandler struct {
	Timeout time.Duration
	Reader  io.Reader // defaults to os.Stdin
	Writer  io.Writer // defaults to os.Stderr
}

// NewApprovalHandler creates an approval handler from the engine config.
func NewApprovalHandler(cfg PolicyConfig) *ApprovalHandler {
	timeout, err := time.ParseDuration(cfg.ApprovalTimeout)
	if err != nil {
		timeout = 5 * time.Minute
	}

	return &ApprovalHandler{
		Timeout: timeout,
		Reader:  os.Stdin,
		Writer:  os.Stderr,
	}
}

// Prompt displays the action details and waits for human approval.
// Returns true if approved, false if rejected or timed out.
func (h *ApprovalHandler) Prompt(input PolicyInput, v Verdict) bool {
	w := h.Writer
	if w == nil {
		w = os.Stderr
	}

	fmt.Fprintf(w, "\n--- APPROVAL REQUIRED ---\n")
	fmt.Fprintf(w, "Action:  %s\n", input.Action)
	if input.Command != "" {
		fmt.Fprintf(w, "Command: %s\n", input.Command)
	}
	if len(input.Targets) > 0 {
		fmt.Fprintf(w, "Targets: %v\n", input.Targets)
	}
	fmt.Fprintf(w, "Reason:  %s\n", v.Reason)
	fmt.Fprintf(w, "Timeout: %s (auto-deny)\n", h.Timeout)
	fmt.Fprintf(w, "Approve? [y/N]: ")

	ch := make(chan bool, 1)
	go func() {
		reader := h.Reader
		if reader == nil {
			reader = os.Stdin
		}
		scanner := bufio.NewScanner(reader)
		if scanner.Scan() {
			response := strings.TrimSpace(scanner.Text())
			ch <- strings.EqualFold(response, "y")
		} else {
			ch <- false
		}
	}()

	select {
	case approved := <-ch:
		return approved
	case <-time.After(h.Timeout):
		fmt.Fprintf(w, "\nTIMEOUT: auto-denied after %s\n", h.Timeout)
		return false
	}
}
