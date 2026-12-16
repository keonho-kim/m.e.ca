// Purpose: Bound simultaneous large output materialization across all commands in one request.
// Pattern: Shared weighted admission with a small-output fast path.
// Usage: Team request context shares one budget; standalone registries own an equivalent budget.
// Related: internal/tools/local/process/command_finish.go, internal/tools/local/command_live.go.
package process

import (
	"context"
	"sync"

	"golang.org/x/sync/semaphore"
)

const projectionBytes = 64 << 20

type projectionKey struct{}
type ProjectionBudget struct {
	once  sync.Once
	slots *semaphore.Weighted
}

func (b *ProjectionBudget) permits() *semaphore.Weighted {
	b.once.Do(func() { b.slots = semaphore.NewWeighted(projectionBytes) })
	return b.slots
}

func WithProjectionBudget(ctx context.Context) context.Context {
	return context.WithValue(ctx, projectionKey{}, &ProjectionBudget{})
}

// Acquire accounts for output strings, redaction and JSON encoding together.
// Pipe capture and process execution never hold this permit.
func projectionCost(bytes int64) int64 {
	if bytes <= 64<<10 {
		return 0
	}
	return min(int64(projectionBytes), bytes*4)
}

func (b *ProjectionBudget) Acquire(ctx context.Context, bytes int64) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cost := projectionCost(bytes)
	if cost == 0 {
		return func() {}, nil
	}
	slots := b.permits()
	if err := slots.Acquire(ctx, cost); err != nil {
		return nil, err
	}
	return sync.OnceFunc(func() { slots.Release(cost) }), nil
}

func (b *ProjectionBudget) TryAcquire(bytes int64) (func(), bool) {
	cost := projectionCost(bytes)
	if cost == 0 {
		return func() {}, true
	}
	slots := b.permits()
	if !slots.TryAcquire(cost) {
		return nil, false
	}
	return sync.OnceFunc(func() { slots.Release(cost) }), true
}

func (r *Registry) ProjectionBudget() *ProjectionBudget {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.projection == nil {
		r.projection = &ProjectionBudget{}
	}
	return r.projection
}

func (output *cappedOutput) retainedBytes() int64 {
	output.mu.Lock()
	defer output.mu.Unlock()
	return output.retainedBytesLocked()
}
func (output *cappedOutput) retainedBytesLocked() int64 {
	if output.spill != nil {
		return int64(output.spill.head + output.spill.tail + 32)
	}
	return int64(output.head.Len() + len(output.tail) + 32)
}
