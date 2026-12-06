// Purpose: Serve the private host registration and ordered response RPC boundary.
// Pattern: Generated protocol adapter.
// Usage: HostService and authenticated HTTP handlers share these methods.
// Related: api/meca/v1/host.proto, internal/host/registry.go.
package serverapi

import (
	"context"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/serverapi/admission"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
)

func (a *API) RegisterHost(ctx context.Context, v *v1.HostRegistration) (*v1.HostConnection, error) {
	if a.Host == nil {
		return nil, a.rpcError(fault.New(diag.Unavailable, diag.HostUnavailable))
	}
	if err := ctx.Err(); err != nil {
		return nil, a.rpcError(err)
	}
	if len(v.GetRegistrationJson()) > 1<<20 {
		return nil, a.rpcError(fault.New(diag.ResourceExhausted, diag.HostCapacity))
	}
	var registration host.Registration
	if err := host.Decode(v.GetRegistrationJson(), &registration); err != nil {
		return nil, a.rpcError(err)
	}
	c, err := a.Host.Register(registration)
	if err != nil {
		return nil, a.rpcError(err)
	}
	admission.ReleaseInput(ctx)
	return &v1.HostConnection{Id: c.ID, Protocol: c.Protocol, App: c.App, Version: c.Version, MaxCalls: int32(c.MaxCalls), MaxPayloadBytes: int64(c.MaxPayloadBytes), MaxEventBytes: int64(c.MaxEventBytes)}, nil
}
func (a *API) RespondHost(ctx context.Context, v *v1.HostResponse) (*v1.HostAcknowledgement, error) {
	if a.Host == nil {
		return nil, a.rpcError(fault.New(diag.Unavailable, diag.HostUnavailable))
	}
	if err := ctx.Err(); err != nil {
		return nil, a.rpcError(err)
	}
	err := a.Host.Submit(host.Response{Connection: v.GetConnectionId(), Call: v.GetCallId(), Sequence: v.GetSequence(), Kind: v.GetKind(), Payload: v.GetPayload()})
	if err != nil {
		return nil, a.rpcError(err)
	}
	admission.ReleaseInput(ctx)
	return &v1.HostAcknowledgement{Sequence: v.Sequence}, nil
}
func hostReference(r *v1.HostReference) *connection.ExternalRef {
	if r == nil {
		return nil
	}
	return &connection.ExternalRef{App: r.App, Ref: r.Ref, Version: r.Version}
}
func wireHostReference(r *connection.ExternalRef) *v1.HostReference {
	if r == nil {
		return nil
	}
	return &v1.HostReference{App: r.App, Ref: r.Ref, Version: r.Version}
}
func (a *API) hostSupport() *v1.HostSupport {
	return &v1.HostSupport{Kinds: []string{"model.prepare", "model.generate", "model.tokens", "tool.prepare", "tool.execute", "cancel", "release"}, MaxRetainedBytes: host.MaxRetainedBytes, Enabled: a.Host != nil, Protocol: host.Protocol, MaxCalls: host.MaxCalls, MaxPayloadBytes: host.MaxPayloadBytes, MaxEventBytes: host.MaxEventBytes}
}

func bindHostContext(ctx context.Context, v *v1.HostContext) (context.Context, error) {
	if v == nil {
		return ctx, nil
	}
	return host.WithRequest(ctx, host.Context{App: v.App, Revision: v.Revision, Instructions: v.Instructions, Selection: v.SelectionJson, ToolVersion: v.ToolVersion, ExternalOnly: v.ExternalOnly})
}

func (a *API) projectHostState(s *v1.Snapshot) {
	if s == nil {
		return
	}
	models := []*v1.Model{s.Model}
	for _, execution := range s.Executions {
		models = append(models, execution.Model)
	}
	if s.Execution != nil {
		models = append(models, s.Execution.Model)
	}
	for _, model := range models {
		if model == nil || model.External == nil {
			continue
		}
		model.ExternalStatus = "unavailable"
		if a.Host != nil {
			_, descriptor, err := a.Host.Model(*hostReference(model.External))
			if err == nil {
				model.ExternalStatus = "connected"
				if !a.Host.Connected() {
					model.ExternalStatus = "disconnected"
				}
				model.Source = descriptor.Source
			}
		}
	}
}
