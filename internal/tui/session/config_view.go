// Purpose: Show the current session and handle idle Swarm transitions.
// Pattern: Event-loop-owned snapshot.
// Usage: The command dispatcher opens this information with !config.
// Related: internal/tui/session/commands.go, internal/tui/session/render.go.
package session

import (
	"context"
	"fmt"

	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/tools/browser/runtime"
)

type swarmStore interface {
	SwarmMode(context.Context) (bool, error)
	SetSwarmMode(context.Context, bool) error
}

func (a *app) toggleSwarm() {
	if a.work.state.active() {
		a.stopNotice = "Finish or cancel the current task before switching Swarm"
		return
	}
	store, ok := a.opts.Store.(swarmStore)
	if !ok || a.opts.Team == nil || a.opts.Team.Spawn == nil {
		a.stopNotice = "Swarm unavailable"
		return
	}
	if err := store.SetSwarmMode(a.ctx, !a.team.swarm); err != nil {
		a.fail(err)
		return
	}
	a.team.swarm = !a.team.swarm
	a.stopNotice = "Swarm OFF"
	if a.team.swarm {
		a.stopNotice = "Swarm ON"
	}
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
	a.configLines = []string{
		"Session  ·  " + a.opts.Session.ID,
		"Mode     " + mode,
		"Model    " + a.connection.selection.Model + "  ·  " + a.connection.selection.Connection.ID,
		fmt.Sprintf("Tokens   %d  ·  %d in  ·  %d out", usage.Input+usage.Output, usage.Input, usage.Output),
		fmt.Sprintf("Cache    %d read  ·  %d written", usage.CacheRead, usage.CacheWrite),
		"TPS      " + speed,
		fmt.Sprintf("Memory   %s  ·  reserved %d / %d MiB", a.memory.label, used>>20, limit>>20),
		"Session DB    " + storage,
		fmt.Sprintf("Browser  %t", runtime.Available(a.opts.State)),
		"MCP      " + servers, "",
		"Any key to return",
	}
}
