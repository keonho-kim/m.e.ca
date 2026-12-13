// Purpose: Encode simulated host replies for transport and integration tests.
// Pattern: External host fixture.
// Usage: Provider, tool and executable tests construct the inbound half of the protocol.
// Related: internal/host/codec.go, internal/host/native_values.go.
package hosttest

import (
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
)

func EncodeEvent(e model.Event) host.ModelEvent {
	v := host.ModelEvent{Event: e, Usage: encodeUsage(e.Usage), DecodeDuration: int64(e.DecodeDuration), InputBytes: e.InputBytes}
	v.Event.Calls = nil
	v.Event.Usage = nil
	for _, c := range e.Calls {
		v.Calls = append(v.Calls, host.EncodeCall(c))
	}
	return v
}

func EncodeResult(r tool.Result) host.ToolResult {
	v := host.ToolResult{Result: r, Started: &r.Started, Source: host.EncodeSource(r.Source), Content: r.Content, Capture: r.Capture}
	v.Result.Content = nil
	v.Result.Source = nil
	v.Result.Capture = nil
	return v
}

func encodeUsage(v *model.TokenUsage) *host.NativeUsage {
	if v == nil {
		return nil
	}
	return &host.NativeUsage{Input: v.Input, Output: v.Output, Cost: v.Cost}
}
