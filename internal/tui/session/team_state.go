// Purpose: Keep the conversation mode and active Team presentation on the terminal loop.
// Pattern: Event-loop-owned feature state.
// Usage: The session snapshots one selected mode before workers start.
// Related: internal/tui/session/team_events.go, internal/tui/session/commands.go.
package session

import (
	"github.com/keonho-kim/meca/internal/agent/work"
	teamview "github.com/keonho-kim/meca/internal/tui/chat/team"
	"github.com/keonho-kim/meca/internal/tui/view"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

type teamMode struct {
	hud                 view.SwarmHUD
	mode                work.Mode
	active, skipInitial bool
	view                teamview.State
}

func (t *teamMode) begin() {
	t.active, t.skipInitial = t.mode == work.Team, t.mode == work.Team
	if t.active {
		t.view.Begin()
	}
}
func (t *teamMode) finish(output *viewport.View) { t.view.Finish(output); t.active = false }
func (a *app) teamCaption() string {
	if a.team.mode != work.Team && !a.team.active {
		return ""
	}
	label := a.language.Text("Team")
	if a.team.view.Count() == 0 {
		return label
	}
	return label + " " + a.team.view.Names()
}

func (a *app) footerModel() string {
	model := a.connection.selection.Model
	if caption := a.teamCaption(); caption != "" {
		model += " · " + caption
	}
	return model
}
