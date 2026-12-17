// Purpose: Collect redacted handoff and failure evidence for the parent without copying child transcripts.
// Pattern: Per-child event reduction.
// Usage: The scheduler attaches evidence to reports before releasing the child.
// Related: internal/commands/teamrequest/assignments.go, internal/commands/teamrequest/schedule.go.
package teamrequest

import (
	"strings"

	"github.com/keonho-kim/meca/internal/agent/record"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
)

type failure struct {
	Code            string `json:"code"`
	Message         string `json:"message"`
	Tool            string `json:"last_failed_tool,omitempty"`
	ToolCode        string `json:"last_tool_code,omitempty"`
	LastIssue       string `json:"last_tool_error,omitempty"`
	Failures        int    `json:"tool_failures,omitempty"`
	ExitCode        *int   `json:"last_exit_code,omitempty"`
	EffectsPossible bool   `json:"effects_possible"`
}

func (r *report) observe(e record.Event, c *coordinator) {
	f := &r.evidence
	if op := e.Operation; op != nil {
		for _, change := range op.Changes {
			for _, path := range []string{change.Path, change.Destination} {
				if path == "" {
					continue
				}
				path = c.base.Vault.Redact(path)
				if r.seenPaths[path] {
					continue
				}
				if r.seenPaths == nil {
					r.seenPaths = make(map[string]bool)
				}
				r.seenPaths[path] = true
				r.paths = append(r.paths, path)
			}
		}
		if process := op.Process; process != nil && process.Status == "exited" {
			f.ExitCode = new(process.ExitCode)
		}
		if op.Started || len(op.Changes) > 0 {
			f.EffectsPossible = true
		}
	}
	if e.Call == nil || e.ToolPhase() != record.ToolFailed || e.ErrorCode == diag.BatchNotExecuted {
		return
	}
	f.Failures++
	f.Tool = c.base.Vault.Redact(e.Call.Name)
	f.ToolCode = e.ErrorCode
	f.LastIssue = c.base.Vault.Redact(e.Text)
	if op := e.Operation; op != nil && op.Failure != nil && e.Kind == "command_finished" {
		f.ToolCode = op.Failure.Code
		f.LastIssue = c.base.Vault.Redact(op.Failure.Error())
	}
}

// Direct file receipts are evidence, not a complete inventory of shell effects.
func (r *report) includeChanges() {
	if len(r.paths) == 0 {
		return
	}
	r.Report = r.Report + "\nObserved file changes (partial): " + strings.Join(r.paths, ", ")
	r.paths = nil
	r.seenPaths = nil
}
