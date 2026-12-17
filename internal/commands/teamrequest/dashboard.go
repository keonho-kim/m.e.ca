// Purpose: Project bounded, redacted child activity for the Swarm dashboard.
// Pattern: Latest snapshot per assignment with change notifications.
// Usage: Single and Team children share the same public event projection.
// Related: internal/commands/teamrequest/assignments.go, internal/serverapi/projection.go.
package teamrequest

import (
	"crypto/rand"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/work"
)

func (s *Service) ClearAssignments() {
	s.mu.Lock()
	s.assignments = nil
	s.mu.Unlock()
}

func (s *Service) Assignments() []work.Assignment {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.assignments)
}

func (c *coordinator) caption(value string, limit int) string {
	text := brief(c.base.Vault.Redact(value), limit)
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	return brief(text, limit)
}

func (b *batch) publishBatch() {
	batchID := rand.Text()
	at := time.Now().Format("15:04:05")
	rows := make([]work.Assignment, len(b.Tasks))
	for i, t := range b.Tasks {
		rows[i] = work.Assignment{ID: batchID + "-" + strconv.Itoa(i+1), Revision: 1, Status: "queued", Time: at, Mode: t.Mode, Title: b.owner.base.Vault.Redact(t.Objective)}
		if t.After > 0 {
			rows[i].Phase = "dependency"
		}
	}
	s := b.owner.service
	s.mu.Lock()
	s.assignments = rows
	s.mu.Unlock()
	if send := b.owner.base.AssignmentsChanged; send != nil {
		send(work.AssignmentUpdate{Replace: true, Rows: slices.Clone(rows)})
	}
}

func (c *coordinator) phase(i int, phase, tool, progress string) {
	// Serialize notices without holding the service lock across callbacks.
	c.publishing.Lock()
	defer c.publishing.Unlock()
	s := c.service
	s.mu.Lock()
	row := &s.assignments[i]
	previous := *row
	switch phase {
	case "completed", "blocked", "failed", "cancelled", "running":
		row.Status = phase
		row.Phase, row.Tool = "", ""
	case "progress":
		row.Progress = progress
	default:
		row.Phase, row.Tool = phase, tool
	}
	if previous == *row {
		s.mu.Unlock()
		return
	}
	row.Revision++
	updated := *row
	// The immutable parent objective travels once per batch or full snapshot.
	updated.Title = ""
	s.mu.Unlock()
	if send := c.base.AssignmentsChanged; send != nil {
		send(work.AssignmentUpdate{Rows: []work.Assignment{updated}})
	}
}

func (c *coordinator) observe(i int, e record.Event) {
	switch e.Kind {
	case "usage_progress", "usage", "generation_finished":
		if notify := c.base.ChildUsageChanged; notify != nil {
			notify(e.Kind != "usage_progress")
		}
	case "model_activity":
		if e.Activity != nil && !e.Activity.Finished && e.Activity.FirstOutput.IsZero() {
			c.phase(i, "model", "", "")
		}
	case "tool_started":
		if e.Call != nil {
			c.phase(i, "tool", c.caption(e.Call.Name, 48), "")
		}
	case "progress", "team_progress", "team_discussion", "team_message":
		text := c.caption(e.Text, 160)
		if text != "" && e.Agent != "" {
			text = brief(c.caption(e.Agent, 32)+" · "+text, 160)
		}
		if text != "" {
			c.phase(i, "progress", "", text)
		}
	}
}
