// Purpose: Run bounded unary host calls and translate normalized remote failures.
// Pattern: Call ownership helper at the host I/O boundary.
// Usage: Prepare, token comparison and tool adapters share this exact response contract.
// Related: internal/host/calls.go, internal/agent/model/capacity.go.
package host

import (
	"context"
	"encoding/json"

	"github.com/keonho-kim/meca/internal/agent/model"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type Failure struct {
	Code            string
	Capacity        int
	Input           int
	RequestedOutput int
	Tokenized       bool
}

func RemoteError(payload []byte) error {
	var v Failure
	if err := Decode(payload, &v); err != nil {
		return err
	}
	switch v.Code {
	case "permission_denied":
		return fault.New(diag.PermissionDenied, diag.HostDenied)
	case "invalid_argument":
		return fault.New(diag.InvalidArgument, diag.HostInvalid, "rejected input")
	case "resource_exhausted":
		return fault.New(diag.ResourceExhausted, diag.HostCapacity)
	case "stale_target":
		return &fault.Failure{Code: diag.StaleTarget, Detail: diag.Text(diag.HostConflict)}
	case "context_limit":
		return &model.ContextLimitError{Capacity: v.Capacity, Input: v.Input, RequestedOutput: v.RequestedOutput, Tokenized: v.Tokenized}
	case "image_input":
		return &model.ImageInputError{}
	case "output_limit":
		return &model.OutputLimitError{Reason: "external model output limit"}
	}
	if v.Code != "unavailable" {
		return fault.New(diag.InvalidArgument, diag.HostInvalid, "failure code")
	}
	return fault.New(diag.Unavailable, diag.HostUnavailable)
}
func (r *Registry) Invoke(ctx context.Context, id, kind string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	call, err := r.Begin(ctx, id, kind, body)
	if err != nil {
		return err
	}
	defer call.Release()
	event, err := call.Next(ctx)
	if err != nil {
		return err
	}
	if event.Kind == "failed" {
		return RemoteError(event.Payload)
	}
	if event.Kind != "done" {
		return fault.New(diag.InvalidArgument, diag.HostInvalid, "unary completion")
	}
	return Decode(event.Payload, output)
}
