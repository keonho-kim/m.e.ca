// Purpose: Yield completed assignments to the parent and block without consuming inference slots.
// Pattern: Request-owned event loop.
// Usage: Native delegation, explicit waiting and implicit waits on progress share collect.
// Related: internal/commands/teamrequest/schedule.go, internal/agent/run/delegate.go.
package teamrequest

import (
	"context"
	"encoding/json"
	"time"

	"github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type control struct {
	owner  *coordinator
	name   string
	target int
}

func (c *coordinator) control(call tool.Call) (tool.Execution, error) {
	op := &control{owner: c, name: call.Name, target: -1}
	if call.Name == "stop" {
		var args struct{ Task int }
		if err := json.Unmarshal(call.Arguments, &args); err != nil {
			return nil, err
		}
		if args.Task < 1 || args.Task > len(c.jobs) || !c.jobs[args.Task-1].active() {
			return nil, fault.Errorf(diag.SwarmPending)
		}
		op.target = args.Task - 1
	}
	return op, nil
}

func (op *control) Preparation() tool.Preparation {
	return tool.Preparation{Name: op.name, Target: "Swarm"}
}
func (op *control) Execute(ctx context.Context) (tool.Result, error) {
	return op.owner.collect(ctx, op.target)
}
func (c *coordinator) Await(ctx context.Context) (string, error) {
	r, err := c.collect(ctx, -1)
	return string(r.Content), err
}

func (c *coordinator) collect(ctx context.Context, stop int) (tool.Result, error) {
	reports := make([]report, 0, c.pending)
	if stop >= 0 {
		j := &c.jobs[stop]
		if j.cancel != nil {
			j.cancel()
		} else {
			reports = append(reports, c.finish(stop, report{Task: stop + 1, Mode: j.mode, Status: "cancelled"}))
		}
	}
	steering := c.base.SteeringReady
	var flush, recheck <-chan time.Time
	for c.pending > 0 {
		if err := ctx.Err(); err != nil {
			return tool.Result{Started: true}, err
		}
		var pressure bool
		reports, pressure = c.admit(ctx, reports)
		if c.pending == 0 {
			break
		}
		if pressure && recheck == nil {
			recheck = time.After(time.Second)
		}
		// Briefly combine adjacent completions. Never wake the parent early
		// when only the reserved reporting call is left.
		if len(reports) > 0 && flush == nil && c.budget.Load() > 1 && (stop < 0 || !c.jobs[stop].active()) {
			flush = time.After(120 * time.Millisecond)
		}
		select {
		case <-ctx.Done():
			return tool.Result{Started: true}, ctx.Err()
		case <-recheck:
			recheck = nil
		case _, open := <-steering:
			steering = nil
			if open && stop < 0 && c.budget.Load() > 1 {
				return c.reports(reports)
			}
		case <-flush:
			flush = nil
			if c.budget.Load() > 1 && len(c.done) == 0 {
				return c.reports(reports)
			}
		case item := <-c.done:
			reports = append(reports, c.finish(item.index, item.result))
		}
	}
	return c.reports(reports)
}

func (c *coordinator) reports(results []report) (tool.Result, error) {
	for i, j := range c.jobs {
		if j.active() {
			results = append(results, report{Task: i + 1, Mode: j.mode, Status: j.status})
		}
	}
	data, err := json.Marshal(results)
	return tool.Result{Started: true, Content: data, Summary: "Swarm reports"}, err
}
