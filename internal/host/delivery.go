// Purpose: Deliver pending host calls and bounded cancellation/preparation-release notices.
// Pattern: Registry-owned replay window with cancellable readers.
// Usage: Host HTTP and RPC streams borrow immutable envelopes until their send completes.
// Related: internal/host/registry.go, internal/serverapi/host.go.
package host

import (
	"context"
	"slices"
	"sort"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (r *Registry) Events(ctx context.Context, id string, after uint64) ([]Envelope, error) {
	for {
		r.mu.Lock()
		if r.closed || id == "" || id != r.connection.ID {
			r.mu.Unlock()
			return nil, fault.New(diag.Unavailable, diag.HostUnavailable)
		}
		if after > r.cursor {
			r.mu.Unlock()
			return nil, fault.New(diag.InvalidArgument, diag.HostInvalid, "cursor")
		}
		var out []Envelope
		first := sort.Search(len(r.events), func(i int) bool { return r.events[i].Cursor > after })
		for _, e := range r.events[first:] {
			if e.Kind == "cancel" || e.Kind == "release" || r.pending[e.Call] != nil {
				out = append(out, e)
			}
		}
		if len(out) == 0 && r.changed == nil {
			r.changed = make(chan struct{})
		}
		changed := r.changed
		r.mu.Unlock()
		if len(out) != 0 {
			return out, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		}
	}
}

// appendEvent requires the registry lock. Deletion must clear the backing tail,
// which can otherwise keep a released input alive outside the payload budget.
func (r *Registry) appendEvent(e Envelope) {
	r.cursor++
	e.Cursor = r.cursor
	e.Connection = r.connection.ID
	r.events = append(r.events, e)
	if len(r.events) > 2048 {
		for i, e := range r.events {
			if r.pending[e.Call] == nil || e.Kind == "cancel" || e.Kind == "release" {
				r.events = slices.Delete(r.events, i, i+1)
				break
			}
		}
	}
	r.wake()
}
