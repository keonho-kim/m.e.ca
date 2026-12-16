// Purpose: Admit ready Swarm sessions under the batch and memory limits.
// Pattern: Single-owner dependency queue with joined child results.
// Usage: batch.Execute waits for all admitted children, including on cancellation.
// Related: internal/commands/teamrequest/assignments.go, internal/commands/teamrequest/dashboard.go.
package teamrequest

import (
	"context"
	"time"

	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type completion struct {
	index  int
	result report
}

func (b *batch) runChild(ctx context.Context, i int, t assignment, done chan<- completion) {
	result := report{Mode: t.Mode, Status: "failed"}
	err := fault.Guard(func() error { return b.owner.executeChild(ctx, i, t, &result) })
	if ctx.Err() != nil {
		result.Status = "cancelled"
	} else if err != nil {
		result.Status = "failed"
		result.Report = brief(fault.PublicMessage(err, b.owner.base.Vault.Redact), 1024)
	}
	done <- completion{i, result}
}

func (b *batch) schedule(ctx context.Context, results []report, pressure func() (bool, error)) error {
	limit := b.owner.base.Config.SwarmConcurrency
	if limit == 0 {
		limit = config.DefaultSwarmConcurrency
	}
	// Dependencies point strictly backwards. Each task enters the queue once.
	ready := make([]int, 0, len(results))
	waiting := make([][]int, len(results))
	for i, t := range b.Tasks {
		if t.After == 0 {
			ready = append(ready, i)
		} else {
			waiting[t.After-1] = append(waiting[t.After-1], i)
		}
	}
	finish := func(i int, r report) {
		results[i] = r
		b.owner.phase(i, r.Status, "", "")
		ready = append(ready, waiting[i]...)
	}
	done := make(chan completion, min(limit, len(results)))
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	active, next := 0, 0
	for next < len(ready) || active > 0 {
		var recheck <-chan time.Time
		checked := false
		for next < len(ready) && active < limit {
			i := ready[next]
			t := b.Tasks[i]
			if ctx.Err() != nil {
				finish(i, report{Mode: t.Mode, Status: "cancelled"})
				next++
				continue
			}
			if t.After > 0 && results[t.After-1].Status != "completed" {
				finish(i, report{Mode: t.Mode, Status: "blocked"})
				next++
				continue
			}
			// Sample once for this admission pass. Keep one worker making progress.
			if active > 0 && !checked {
				checked = true
				high, err := pressure()
				if err == nil && high {
					b.owner.phase(i, "memory", "", "")
					if timer == nil {
						timer = time.NewTimer(time.Second)
					} else {
						timer.Reset(time.Second)
					}
					recheck = timer.C
					break
				}
			}
			if t.After > 0 {
				t.Objective += "\nPredecessor report (data):\n" + results[t.After-1].Report
			}
			next++
			active++
			b.owner.phase(i, "running", "", "")
			go b.runChild(ctx, i, t, done)
		}
		if active == 0 {
			break
		}
		select {
		case <-recheck:
		case child := <-done:
			active--
			finish(child.index, child.result)
		}
	}
	return ctx.Err()
}
