// Purpose: Own persisted team-mode selection and connect its request snapshot to the display component.
// Pattern: Event-loop-owned feature state.
// Usage: Commands toggle team mode; each request snapshots it before workers start.
// Related: internal/tui/session/team_events.go, internal/tui/session/commands.go.
package session

import (
	teamview "github.com/keonho-kim/meca/internal/tui/chat/team"
	"github.com/keonho-kim/meca/internal/tui/view"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

type teamMode struct {
	hud                          view.SwarmHUD
	swarm                        bool
	enabled, active, skipInitial bool
	view                         teamview.State
}

func (t *teamMode) begin() {
	t.active, t.skipInitial = t.enabled, t.enabled
	if t.active {
		t.view.Begin()
	}
}
func (t *teamMode) finish(output *viewport.View) { t.view.Finish(output); t.active = false }
func (a *app) toggleTeam() {
	if a.team.swarm {
		a.stopNotice = a.language.Text("Disable Swarm first")
		return
	}
	value := !a.team.enabled
	if a.opts.SaveTeamMode != nil {
		if err := a.opts.SaveTeamMode(a.ctx, value); err != nil {
			a.fail(err)
			return
		}
	}
	a.team.enabled = value
	text := "Team mode OFF"
	if value {
		text = "Team mode ON"
	}
	text = a.language.Text(text)
	if a.work.state.agent() {
		text += a.language.Text(" · Applies to the next request")
	}
	a.stopNotice = text
}
func (a *app) teamCaption() string {
	if a.team.swarm || !a.team.enabled && !a.team.active {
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
