// Purpose: Own task interruption and the compaction indicator timer.
// Pattern: Event-loop state transitions.
// Usage: Esc and runtime phase notices update Activity; shutdown disposes the timer.
// Related: internal/tui/session/app.go, internal/tui/session/tasks.go, internal/tui/view/activity.go.
package session

import (
	"github.com/keonho-kim/meca/internal/agent/work"
	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/tui/view"
)

func (a *app) activity() view.Activity {
	agent, timing := a.chat.currentAttempt()
	return view.Activity{Swarm: a.team.mode == work.Swarm && a.page == "chat", Language: a.language, MemoryUsage: a.memory.label, Elapsed: a.work.elapsed, Timing: timing, TimingAgent: agent, Running: a.work.state.active(), Compressing: a.work.compressing, Dots: a.work.indicatorDots, ShowCost: a.connection.selection.Connection.Kind == connection.OpenRouter}
}
func (a *app) interruptTask() {
	if !a.work.state.agent() || !a.work.state.active() || a.work.cancel == nil {
		return
	}
	a.restorePending()
	a.files.cancelDirectory()
	a.work.state.stop()
	a.stopElapsed()
	a.work.cancel()
	a.stopCompression()
	a.page = "chat"
	a.choices = nil
	a.closeCommandHints()
	a.status = ""
	a.clearToolActivity()
	a.stopNotice = a.language.Text("Stopping and cleaning up")
}
func (a *app) startCompression() {
	if a.work.state.stopping() {
		return
	}
	a.work.compressing = true
	a.work.refreshIndicator()
}

func (a *app) stopCompression() {
	a.work.compressing = false
	a.work.refreshIndicator()
}
