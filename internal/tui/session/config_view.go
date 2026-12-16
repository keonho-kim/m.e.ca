// Purpose: Display session details, edit global Swarm concurrency and toggle idle Swarm mode.
// Pattern: Event-loop draft with a joined settings writer.
// Usage: The command dispatcher opens this information with !config.
// Related: internal/tui/session/commands.go, internal/tui/session/render.go.
package session

import (
	"context"
	"fmt"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/tools/browser/runtime"
	"github.com/keonho-kim/meca/internal/tui/view"
)

type swarmStore interface {
	SwarmMode(context.Context) (bool, error)
	SetSwarmMode(context.Context, bool) error
}

func (a *app) toggleSwarm() {
	if a.work.state.active() {
		a.stopNotice = a.language.Text("Stop before switching Swarm")
		return
	}
	store, ok := a.opts.Store.(swarmStore)
	if !ok || a.opts.Team == nil || a.opts.Team.Spawn == nil {
		a.stopNotice = a.language.Text("Swarm unavailable")
		return
	}
	if err := store.SetSwarmMode(a.ctx, !a.team.swarm); err != nil {
		a.fail(err)
		return
	}
	a.team.swarm = !a.team.swarm
	a.team.hud = view.SwarmHUD{}
	a.stopNotice = ""
}

func (a *app) showConfig() {
	usage := a.chat.displayTokens()
	used, limit := processmemory.Reservations()
	speed := "—"
	if _, attempt := a.chat.currentAttempt(); attempt != nil {
		if rate := attempt.Speed.Rate(); rate != nil {
			speed = fmt.Sprintf("%.1f", *rate)
		}
	}
	mode := "Single"
	if a.team.enabled {
		mode = "Team"
	}
	if a.team.swarm {
		mode = "Swarm"
	}
	servers := "—"
	if a.opts.MCP != nil {
		servers = a.opts.MCP.EnabledNames()
	}
	storage := "—"
	if store, ok := a.opts.Store.(interface{ StorageBytes() (int64, int64, error) }); ok {
		if size, capacity, err := store.StorageBytes(); err == nil {
			storage = fmt.Sprintf("%.1f / %d MiB", float64(size)/(1<<20), capacity>>20)
		}
	}
	a.configPanel = &configPanel{value: a.opts.Config.SwarmConcurrency, lines: []string{
		"Session  ·  " + a.opts.Session.ID,
		"Mode     " + mode,
		"Model    " + a.connection.selection.Model + "  ·  " + a.connection.selection.Connection.ID,
		fmt.Sprintf("Tokens   %d  ·  %d in  ·  %d out", usage.Input+usage.Output, usage.Input, usage.Output),
		fmt.Sprintf("Cache    %d read  ·  %d written", usage.CacheRead, usage.CacheWrite),
		"TPS      " + speed,
		fmt.Sprintf("Memory   %s  ·  reserved %d / %d MiB", a.memory.label, used>>20, limit>>20),
		"Session DB    " + storage,
		fmt.Sprintf("Browser  %t", runtime.Available(a.opts.State)),
		"MCP      " + servers,
	}}
}

type configPanel struct {
	lines          []string
	value          int
	saving, failed bool
}

type configSaveResult struct {
	value int
	err   error
}

func (a *app) renderConfig(width, height int) {
	panel := a.configPanel
	for i, line := range panel.lines[:min(height-3, len(panel.lines))] {
		view.Text(a.screen, 0, i, width, line, tcell.StyleDefault)
	}
	y := min(height-2, len(panel.lines)+1)
	label := fmt.Sprintf("swarm_concurrency   ← %d →", panel.value)
	if width < 26 {
		label = fmt.Sprintf("Swarm  ← %d →", panel.value)
	}

	hint := a.language.Text("Swarm edit keys")
	if !a.team.swarm {
		label = fmt.Sprintf("swarm_concurrency   %d", panel.value)
		if width < 22 {
			label = fmt.Sprintf("Swarm  %d", panel.value)
		}
		hint = a.language.Text("Swarm edit disabled")
	}
	view.Text(a.screen, 0, y, width, label, tcell.StyleDefault.Bold(a.team.swarm).Dim(!a.team.swarm))
	if panel.saving {
		hint = a.language.Text("Saving settings")
	}
	if panel.failed {
		hint = a.language.Text("Swarm save failed")
	}
	view.Text(a.screen, 0, y+1, width, hint, tcell.StyleDefault)
}

func (a *app) configKey(key tcell.Key) {
	panel := a.configPanel
	if panel.saving {
		return
	}
	if !a.team.swarm {
		if key == tcell.KeyEnter || key == tcell.KeyEscape {
			a.configPanel = nil
		}
		return
	}
	switch key {
	case tcell.KeyLeft:
		panel.failed = false
		panel.value = max(1, panel.value-1)
	case tcell.KeyRight:
		panel.failed = false
		panel.value = min(config.MaxSwarmConcurrency, panel.value+1)
	case tcell.KeyEscape:
		a.configPanel = nil
	case tcell.KeyEnter:
		if panel.value == a.opts.Config.SwarmConcurrency {
			a.configPanel = nil
			return
		}
		panel.saving, panel.failed = true, false
		value, update := panel.value, a.opts.UpdateConfig
		a.workers.Add(1)
		go func() {
			defer a.workers.Done()
			ctx, cancel := context.WithTimeout(a.ctx, 3*time.Second)
			defer cancel()
			_, err := update(ctx, func(cfg *config.Config) { cfg.SwarmConcurrency = value })
			_ = a.post(a.ctx, notice{ConfigSave: &configSaveResult{value: value, err: err}})
		}()
	}
}

func (a *app) receiveConfigSave(result *configSaveResult) {
	if result.err != nil {
		a.configPanel.saving, a.configPanel.failed = false, true
		return
	}
	a.opts.Config.SwarmConcurrency = result.value
	a.configPanel = nil
}
