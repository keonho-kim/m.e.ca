// Purpose: Own task worker lifecycle and exchange runtime results and terminal outcomes.
// Pattern: Cancellable worker lifecycle.
// Usage: Started by local chat submission or chat input; joined by Run.
// Related: internal/agent/session/request.go, internal/agent/run/run.go, internal/tui/session/events.go.
package session

import (
	"context"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	tasksession "github.com/keonho-kim/meca/internal/agent/session"
	"github.com/keonho-kim/meca/internal/agent/work"
	"github.com/keonho-kim/meca/internal/commands/agentrequest"
	requestinput "github.com/keonho-kim/meca/internal/commands/input"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/tui/view"
)

func (a *app) startRequest(input requestinput.Request) {
	if a.work.state.active() {
		return
	}
	swarmMode := a.team.swarm && !input.CompactOnly
	teamMode := !swarmMode && a.team.enabled && !input.CompactOnly
	if (swarmMode || teamMode) && a.opts.Team == nil {
		a.status = a.language.Text("Team execution is unavailable")
		return
	}
	if a.team.swarm {
		a.team.hud = view.SwarmHUD{}
	}
	if teamMode {
		a.team.begin()
	}
	a.chat.output.Follow = true
	a.chat.setStream("", "")
	clear(a.chat.attempts)
	a.chat.runSummary = nil
	a.chat.retry = retryNotice{}
	a.stopNotice = ""
	a.work.state = workerAgent
	a.clearToolActivity()
	a.startElapsed()
	a.status = ""
	ctx, cancel := context.WithCancel(a.ctx)
	a.work.cancel = cancel
	var steering chan requestinput.Request
	if !input.CompactOnly {
		steering = make(chan requestinput.Request, 16)
	}
	a.compose.steering = steering
	var steeringReady chan struct{}
	if teamMode {
		steeringReady = make(chan struct{}, 1)
	}
	a.compose.steeringReady = steeringReady
	reader, settings := a.opts.Files, policy.System
	exists := func(ctx context.Context, path string) bool {
		_, err := reader.Reference(ctx, settings, path)
		return err == nil
	}
	options := agentrequest.Options{Runtime: agentrequest.Runtime{Config: a.opts.Config, Selection: a.connection.selection, Session: a.opts.Session,
		Tools: a.opts.Tools, Skills: a.opts.Skills, Store: a.opts.Store, Vault: a.opts.Vault,
		LoadPrompts: a.opts.LoadPrompts}, SteeringReady: steeringReady, CompactOnly: input.CompactOnly,
		PollSteering: func() []string {
			var out []string
			for {
				select {
				case request := <-steering:
					out = append(out, request.Resolve(ctx, exists))
				default:
					return out
				}
			}
		}, Generator: a.connection.client,
	}
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		defer cancel()
		options.Text = input.Resolve(ctx, exists)
		options.Images = input.Images
		delivery := requestDelivery{team: teamMode}
		emit := func(event runrecord.Event) error {
			return delivery.emit(ctx, a.ctx, a.events, event)
		}
		if teamMode {
			result, err := a.opts.Team.Run(ctx, options, emit)
			delivery.post(a.ctx, a.events, notice{Done: true, Err: err, RunStatus: result.Status})
			return
		}
		request := agentrequest.New(options)
		if swarmMode {
			options.AssignmentsChanged = func(update work.AssignmentUpdate) { _ = a.post(ctx, notice{SwarmChanged: &update}) }
			request = a.opts.Team.Swarm(options)
		}
		result, err := tasksession.Execute(ctx, request, emit)
		delivery.post(a.ctx, a.events, notice{Done: true, CompactOnly: input.CompactOnly, Err: err, RunStatus: result.Status})
	}()
}
