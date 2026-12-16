// Purpose: Show live Swarm assignments without consuming editable input or file reference rows.
// Pattern: Bounded presentation snapshot, refreshed only on assignment changes.
// Usage: Session receives assignment snapshots and Chat reserves and draws the visible rows.
// Related: internal/tui/session/render_chat.go, internal/commands/teamrequest/dashboard.go.
package view

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/keonho-kim/meca/internal/agent/work"
)

var swarmAccent = tcell.StyleDefault.Foreground(color.DeepSkyBlue).Bold(true)

// Running and blocked work takes precedence when only a few rows fit.
var swarmStates = [...]struct{ status, key string }{
	{"running", "Running"}, {"failed", "Failed"}, {"blocked", "Swarm blocked"},
	{"cancelled", "Swarm cancelled"}, {"queued", "Swarm queued"}, {"completed", "Completed"},
}

type SwarmHUD struct {
	rows                              []work.Assignment
	finished, failed, running, queued int
}

func NewSwarmHUD(rows []work.Assignment) SwarmHUD {
	h := SwarmHUD{rows: rows}
	for _, row := range rows {
		h.count(row, 1)
	}
	return h
}

func (h *SwarmHUD) Apply(update work.AssignmentUpdate) {
	if update.Replace {
		*h = NewSwarmHUD(update.Rows)
		return
	}
	for _, row := range update.Rows {
		for i, old := range h.rows {
			if old.ID != row.ID || old.Revision >= row.Revision {
				continue
			}
			h.count(old, -1)
			h.rows[i] = row
			h.count(row, 1)
			break
		}
	}
}

func (h *SwarmHUD) count(row work.Assignment, delta int) {
	switch row.Status {
	case "running":
		h.running += delta
	case "queued":
		h.queued += delta
	case "completed":
		h.finished += delta
	default:
		h.finished += delta
		h.failed += delta
	}
}

func activityLabel(a Activity, row work.Assignment, fallback string) string {
	switch row.Phase {
	case "model":
		return a.Language.Text("Swarm model")
	case "waiting":
		return a.Language.Text("Swarm waiting")
	case "dependency":
		return a.Language.Text("Swarm dependency")
	case "memory":
		return a.Language.Text("Swarm memory")
	case "tool":
		return row.Tool
	}
	return a.Language.Text(fallback)
}

func (h SwarmHUD) Height(available int, active bool) int {
	// Keep at least two transcript rows and give the input menu priority.
	if available < 3 {
		return 0
	}
	if !active {
		return 1
	}
	count := min(len(h.rows), 4)
	details := 0
	for _, r := range h.rows {
		if r.Status == "running" && r.Progress != "" {
			details++
		}
	}
	return min(available-2, 1+count+min(count, details), max(2, available/2))
}

func (h SwarmHUD) draw(screen tcell.Screen, width int, layout ComposerLayout, a Activity) {
	if layout.SwarmRows == 0 {
		return
	}
	y := layout.CandidateY - layout.SwarmRows
	label := a.Language.Text("Swarm ready")
	if a.Running {
		label = a.Language.Text("Assigning work")
	}
	total := len(h.rows)
	if total > 0 {
		key := "Swarm progress"
		if h.finished == total {
			key = "Swarm settled"
		}
		label = fmt.Sprintf("%s %d/%d", a.Language.Text(key), h.finished, total)
		if width >= 62 {
			label = strings.Repeat("■", h.finished) + strings.Repeat("□", total-h.finished) + " " + label
		}
		if h.running > 0 {
			label += fmt.Sprintf(" · %s %d", a.Language.Text("Running"), h.running)
		}
		if h.queued > 0 {
			label += fmt.Sprintf(" · %s %d", a.Language.Text("Swarm queued"), h.queued)
		}
		if h.failed > 0 {
			label += fmt.Sprintf(" · %s %d", a.Language.Text("Swarm incomplete"), h.failed)
		}
	}
	x := Text(screen, 0, y, width, "─ "+label+" ", swarmAccent)
	if x < width {
		screen.FillArea(x, y, width-x, 1, '─', swarmAccent.Dim(true))
	}
	remaining := layout.SwarmRows - 1
	if remaining == 0 {
		return
	}
	visible := min(remaining, len(h.rows), 4)
	for _, phase := range swarmStates {
		for i, row := range h.rows {
			if row.Status != phase.status {
				continue
			}
			y++
			state := activityLabel(a, row, phase.key)
			style := tcell.StyleDefault
			switch phase.status {
			case "running":
				style = swarmAccent
			case "failed", "blocked", "cancelled":
				style = style.Foreground(color.Orange)
			default:
				style = style.Dim(true)
			}
			mode := "Single"
			if row.Mode == "team" {
				mode = "Team"
			}
			prefix := fmt.Sprintf(" %d  %s · %s · ", i+1, mode, state)
			if width >= 64 {
				prefix += row.Time + " · "
			}
			x := Text(screen, 0, y, width, prefix, style)
			Text(screen, x, y, width-x, row.Title, tcell.StyleDefault)
			visible--
			remaining--
			if remaining > visible && row.Progress != "" {
				y++
				Text(screen, 0, y, width, "    ↳ "+row.Progress, tcell.StyleDefault.Dim(true))
				remaining--
			}
			if visible == 0 {
				return
			}
		}
	}
}
