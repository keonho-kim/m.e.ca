// Purpose: Accept ordered host responses and recognize exact byte retries without serialization.
// Pattern: Registry-owned sequence log with payload-independent replay fingerprints.
// Usage: HTTP and RPC responses transfer immutable payloads to the pending call queue.
// Related: internal/host/calls.go, internal/host/registry.go.
package host

import (
	"crypto/sha256"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (r *Registry) Submit(event Response) error {
	if len(event.Payload) > MaxEventBytes || event.Sequence == 0 || event.Sequence > MaxSequences {
		return fault.New(diag.InvalidArgument, diag.HostInvalid, "response bounds")
	}
	var tag byte
	switch event.Kind {
	case "event":
		tag = 1
	case "done":
		tag = 2
	case "failed":
		tag = 3
	default:
		return fault.New(diag.InvalidArgument, diag.HostInvalid, "response kind")
	}
	digest := sha256.New()
	_, _ = digest.Write([]byte{tag})
	_, _ = digest.Write(event.Payload)
	var hash [sha256.Size]byte
	digest.Sum(hash[:0])
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || event.Connection != r.connection.ID {
		return fault.New(diag.Conflict, diag.HostConflict)
	}
	c := r.pending[event.Call]
	hashes := r.recent[event.Call]
	if c != nil {
		hashes = c.hashes
	} else if hashes == nil {
		return fault.New(diag.NotFound, diag.HostConflict)
	}
	if event.Sequence <= uint64(len(hashes)) {
		if hashes[event.Sequence-1] == hash {
			return nil
		}
		return fault.New(diag.Conflict, diag.HostConflict)
	}
	if c == nil || c.done || c.err != nil || event.Sequence != uint64(len(hashes))+1 {
		return fault.New(diag.Conflict, diag.HostConflict)
	}
	if len(c.responses) >= 8 || r.bytes+len(event.Payload) > MaxRetainedBytes {
		return fault.New(diag.ResourceExhausted, diag.HostCapacity)
	}
	c.hashes = append(c.hashes, hash)
	c.done = event.Kind != "event"
	c.responses = append(c.responses, event)
	r.bytes += len(event.Payload)
	r.wake()
	return nil
}
