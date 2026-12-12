// Purpose: Coordinate retained context and transient work under one configurable process reservation budget.
// Pattern: Process-owned nonblocking admission with reserved payload-completion headroom.
// Usage: Category reservations charge this ledger before allocating and return their charge on release.
// Related: internal/processmemory/context.go, internal/processmemory/transient.go, docs/memory.md.
package processmemory

import (
	"os"
	"strconv"
	"sync"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const DefaultBytes int64 = 512 << 20

type aggregateBudget struct {
	mu                   sync.Mutex
	used, working, limit int64
	err                  error
}

var processBudget = sync.OnceValue(func() *aggregateBudget {
	limit, err := memoryLimit(os.Getenv("MECA_MEMORY_BUDGET_MIB"))
	return &aggregateBudget{limit: limit, err: err}
})

func memoryLimit(value string) (int64, error) {
	if value == "" {
		return DefaultBytes, nil
	}
	mib, err := strconv.ParseInt(value, 10, 64)
	if err != nil || mib < 128 || mib > 1<<20 {
		return 0, fault.New(diag.InvalidArgument, diag.ProcessMemoryBudgetInvalid)
	}
	return mib << 20, nil
}

func (b *aggregateBudget) resize(delta int64, working bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if delta > 0 {
		if b.err != nil {
			return b.err
		}
		if delta > b.limit-b.used || working && delta > b.limit-b.limit/8-b.working {
			return fault.New(diag.ResourceExhausted, diag.ProcessMemoryLimit)
		}
	}
	b.used += delta
	if working {
		b.working += delta
	}
	return nil
}

// Reservation describes logical ownership, not the Go heap, native allocations or external processes.
type Reservation struct{ Used, Limit, Working, CompletionHeadroom int64 }

func Reserved() Reservation {
	b := processBudget()
	b.mu.Lock()
	defer b.mu.Unlock()
	return Reservation{Used: b.used, Limit: b.limit, Working: b.working, CompletionHeadroom: b.limit / 8}
}
