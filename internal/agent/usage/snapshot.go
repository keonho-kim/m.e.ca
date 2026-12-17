// Purpose: Freeze reported usage and calculate live or final aggregate throughput.
// Pattern: Bounded reduction over active attempts.
// Usage: Terminal and server read live snapshots, journals persist final measurements.
// Related: internal/agent/usage/request.go, internal/agent/record/statistics.go.
package usage

import (
	"time"

	"github.com/keonho-kim/meca/internal/agent/record"
)

// RefreshInterval bounds presentation updates without delaying completion.
const RefreshInterval = 250 * time.Millisecond

// Snapshot never includes time spent exclusively in tool work, queues or retry backoff.
func (r *Request) Snapshot(final bool) record.Statistics {
	if r == nil {
		return record.Statistics{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	s := record.Statistics{ElapsedMillis: now.Sub(r.started).Milliseconds(), Concurrent: r.concurrent,
		CodeExecutions: r.code, ToolExecutions: r.tools, GenerationMillis: r.measured.Milliseconds()}
	if !r.first.IsZero() {
		s.FirstOutputMillis = new(max(0, r.first.Sub(r.started).Milliseconds()))
	}
	active := r.busy
	if len(r.active) > 0 {
		active += now.Sub(r.busySince)
	}
	s.ActiveMillis = active.Milliseconds()
	t := r.done
	var speed float64
	measured := false
	for a := range r.active {
		if len(r.active) == 1 && !a.produced && !a.reported {
			s.WaitingSince = a.started
		}
		if a.reported {
			t.add(&a.current)
		}
		if now.Sub(a.sample) <= 2*time.Second && a.speed.Duration > 0 {
			speed += float64(a.speed.Output) / a.speed.Duration.Seconds()
			measured = true
		}
	}
	if t.received {
		u := t.tokens
		if t.priced {
			u.Cost = new(t.cost)
			u.CostPartial = t.missing
		}
		s.Usage = &u
		if final && active > 0 {
			s.TPS = new(float64(u.Output) / active.Seconds())
		} else if measured {
			s.TPS = new(speed)
		}
	}
	return s
}
