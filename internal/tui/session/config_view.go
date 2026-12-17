// Purpose: Display the mode selector and session settings with an editable Swarm limit.
// Pattern: Event-loop draft with a joined settings writer.
// Usage: The command dispatcher opens this information with !config or !mode.
// Related: internal/tui/session/commands.go, internal/tui/session/render.go.
package session

import (
	"context"
	"fmt"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/keonho-kim/meca/internal/agent/work"
	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/tools/browser/runtime"
	"github.com/keonho-kim/meca/internal/tui/view"
)

func (a *app) showConfig() {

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
	a.configPanel = &configPanel{mode: a.team.mode, value: a.opts.Config.SwarmConcurrency,
		details: &configDetails{storage: storage, servers: servers, browser: runtime.Available(a.opts.State)}}
}

type configDetails struct {
	storage, servers string
	browser          bool
}

func (a *app) configLines(info *configDetails) []string {
	tokens := a.chat.displayTokens()
	stats := a.chat.measurements
	rate := "TPS      —"
	if stats.TPS != nil {
		rate = a.language.Format("TPS      %.1f", *stats.TPS)
	}
	if stats.FirstOutputMillis != nil {
		rate += fmt.Sprintf("  ·  TTFT %d ms", *stats.FirstOutputMillis)
	}
	used, limit := processmemory.Reservations()
	return []string{
		"Session  ·  " + a.opts.Session.ID,
		"Model    " + a.connection.selection.Model + "  ·  " + a.connection.selection.Connection.ID,
		fmt.Sprintf("Tokens   %d  ·  %d in  ·  %d out", tokens.Input+tokens.Output, tokens.Input, tokens.Output),
		fmt.Sprintf("Cache    %d read  ·  %d written", tokens.CacheRead, tokens.CacheWrite),
		rate, a.language.Charge(tokens),
		fmt.Sprintf("Memory   %s  ·  reserved %d / %d MiB", a.memory.label, used>>20, limit>>20),
		"Session DB    " + info.storage,
		fmt.Sprintf("Browser  %t", info.browser),
		"MCP      " + info.servers,
	}
}

type configPanel struct {
	mode           work.Mode
	limit          bool
	message        string
	details        *configDetails
	value          int
	saving, failed bool
}

type configSaveResult struct {
	value int
	err   error
}

func (a *app) renderConfig(width, height int) {
	panel := a.configPanel
	lang := a.language.Text
	normal := tcell.StyleDefault
	selectMode := normal.Bold(!panel.limit)
	row := 1
	if height == 4 && width < 17 {
		row = 0
	} else {
		view.Text(a.screen, 0, 0, width, lang("Mode"), selectMode)
	}
	x := 0
	for mode := work.Single; mode <= work.Swarm; mode++ {
		label := mode.String()
		if width >= 23 {
			label = " " + label + " "
		}
		if x+len(label) > width {
			row++
			x = 0
		}
		style := normal.Dim(true)
		if mode == panel.mode {
			style = selectMode.Reverse(true)
		}
		x += view.Text(a.screen, x, row, width-x, label, style) + 1
	}
	hint := lang("Mode keys")
	y := 3
	if panel.details != nil {
		lines := a.configLines(panel.details)
		label := fmt.Sprintf("swarm_concurrency   ← %d →", panel.value)
		if width < 27 {
			label = fmt.Sprintf("← %d →", panel.value)
		}
		if panel.mode == work.Swarm {
			hint = lang("Swarm edit keys")
			view.Text(a.screen, 0, row+1, width, label, normal.Reverse(panel.limit))
		}
		for i, line := range lines[:min(max(height-5, 0), len(lines))] {
			view.Text(a.screen, 0, i+4, width, line, normal)
			y = i + 5
		}
	}
	if panel.saving {
		hint = lang("Saving settings")
	}
	if panel.failed {
		hint = lang("Swarm save failed")
	}
	if panel.message != "" {
		hint = panel.message
	}
	view.Text(a.screen, 0, min(height-1, y+1), width, hint, normal)
}

func (a *app) configKey(key tcell.Key) {
	panel := a.configPanel
	if panel.saving {
		return
	}
	panel.failed = false
	panel.message = ""
	switch key {
	case tcell.KeyEscape:
		a.configPanel = nil
	case tcell.KeyTab, tcell.KeyUp, tcell.KeyDown:
		if panel.details != nil {
			if panel.mode == work.Swarm {
				panel.limit = !panel.limit
			}
			return
		}
		if key == tcell.KeyUp {
			panel.mode = (panel.mode + 2) % 3
		} else {
			panel.mode = (panel.mode + 1) % 3
		}
	case tcell.KeyLeft, tcell.KeyRight:
		step := 1
		if key == tcell.KeyLeft {
			step = -1
		}
		if panel.limit {
			panel.value = max(1, min(config.MaxSwarmConcurrency, panel.value+step))
		} else {
			panel.mode = work.Mode((int(panel.mode) + step + 3) % 3)
		}
	case tcell.KeyEnter:
		if panel.mode != a.team.mode {
			if !a.selectMode(panel) {
				return
			}
		}
		if panel.mode != work.Swarm || panel.value == a.opts.Config.SwarmConcurrency {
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

func (a *app) selectMode(panel *configPanel) bool {
	if a.work.state.active() && (panel.mode == work.Swarm || a.team.mode == work.Swarm) {
		panel.message = a.language.Text("Stop before switching Swarm")
		return false
	}
	if panel.mode == work.Swarm && (a.opts.Team == nil || a.opts.Team.Spawn == nil) {
		panel.message = a.language.Text("Swarm unavailable")
		return false
	}
	if panel.mode == work.Team && a.opts.Team == nil {
		panel.message = a.language.Text("Team execution is unavailable")
		return false
	}
	if err := a.opts.Store.SetExecutionMode(a.ctx, panel.mode); err != nil {
		panel.failed = true
		return false
	}
	if a.team.mode == work.Swarm && a.opts.Team != nil {
		a.opts.Team.ClearAssignments()
	}
	a.team.mode = panel.mode
	a.team.hud = view.SwarmHUD{}
	a.stopNotice = a.language.Text("Mode") + " · " + panel.mode.String()
	if a.work.state.agent() {
		a.stopNotice += a.language.Text(" · Applies to the next request")
	}
	return true
}
