// Purpose: Collect bounded handoff and failure evidence for the parent without copying child transcripts.
// Pattern: Per-child event reduction.
// Usage: The scheduler attaches evidence to reports before releasing the child.
// Related: internal/commands/teamrequest/assignments.go, internal/commands/teamrequest/schedule.go.
package teamrequest

import (
	"slices"
	"strings"

	"github.com/keonho-kim/meca/internal/agent/record"
)

type failure struct {
	Code            string `json:"code"`
	Message         string `json:"message"`
	Tool            string `json:"last_failed_tool,omitempty"`
	LastIssue       string `json:"last_tool_error,omitempty"`
	Failures        int    `json:"tool_failures,omitempty"`
	ExitCode        *int   `json:"last_exit_code,omitempty"`
	EffectsPossible bool   `json:"effects_possible"`
}

func (r *report) observe(e record.Event, c *coordinator) {
	f := &r.evidence
	if op := e.Operation; op != nil {
		for _, change := range op.Changes {
			if len(r.paths) >= 8 {
				break
			}
			for _, path := range []string{change.Path, change.Destination} {
				if path == "" || len(r.paths) >= 8 {
					continue
				}
				path = c.caption(path, 180)
				if !slices.Contains(r.paths, path) {
					r.paths = append(r.paths, path)
				}
			}
		}
		if op.Started || len(op.Changes) > 0 {
			f.EffectsPossible = true
		}
		if op.Process != nil && op.Process.Status == "exited" && op.Process.ExitCode != 0 {
			f.ExitCode = new(op.Process.ExitCode)
		}
	}
	if e.Kind == "tool_failed" && e.Call != nil {
		f.Tool = c.caption(e.Call.Name, 48)
		f.LastIssue = c.caption(e.Text, 256)
		f.Failures++
	}
}

// Direct file receipts are evidence, not a complete inventory of shell effects.
func (r *report) includeChanges() {
	if len(r.paths) == 0 {
		return
	}
	r.Report = brief(r.Report, 6500) + "\nObserved file changes (partial): " + strings.Join(r.paths, ", ")
	r.paths = nil
}
