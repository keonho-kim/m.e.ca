// Purpose: Serialize external effects whose app resource conflict scopes are not locally observable.
// Pattern: Context-cancellable effect admission.
// Usage: External tools reserve immediately before execution and release after result collection.
// Related: internal/tools/external/executor.go, internal/host/registry.go.
package host

import (
	"context"
	"sync"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (r *Registry) AcquireEffect(ctx context.Context) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case r.effects <- struct{}{}:
		// A closed registry and an available permit can become ready together.
		select {
		case <-r.done:
			<-r.effects
			return nil, fault.New(diag.Unavailable, diag.HostUnavailable)
		default:
			return sync.OnceFunc(func() { <-r.effects }), nil
		}
	case <-r.done:
		return nil, fault.New(diag.Unavailable, diag.HostUnavailable)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
