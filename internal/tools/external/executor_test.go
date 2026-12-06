// Purpose: Verify canceled external effects retain their observed results and stale plans never mutate.
// Pattern: Controlled external effect boundary tests.
// Usage: go test -race ./internal/tools/external.
// Related: internal/tools/external/executor.go, internal/host/calls.go.
package external

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/policy"
)

func TestCancellationPreservesActualEffect(t *testing.T) {
	r := host.New()
	defer r.Close()
	c, err := r.Register(host.Registration{Protocol: host.Protocol, App: "app", Version: "v1", Tools: []tool.Definition{{Name: "canvas", Description: "Save canvas", Effect: policy.Change}}})
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(r, host.Context{App: "app", ToolVersion: "v1", Revision: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	serve, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan struct{})
	var effects atomic.Int32
	go func() {
		defer close(done)
		var cursor uint64
		for {
			events, err := r.Events(serve, c.ID, cursor)
			if err != nil {
				return
			}
			for _, event := range events {
				cursor = event.Cursor
				var value any
				switch event.Kind {
				case "tool.prepare":
					var p PrepareRequest
					_ = host.Decode(event.Payload, &p)
					value = Prepared{Ref: event.Call, Binding: p.Binding, Revision: "r1", Approval: tool.Approval{Target: "canvas:one"}}
				case "tool.execute":
					var p ExecuteRequest
					_ = host.Decode(event.Payload, &p)
					effects.Add(1)
					cancel()
					value = Executed{Ref: p.Prepared.Ref, Binding: p.Prepared.Binding, Result: host.EncodeResult(tool.Result{Started: true, Failed: true, Content: json.RawMessage(`{"saved":true,"partial":true}`), Versions: map[string]string{"canvas:one": "r2"}})}
				default:
					continue
				}
				body, _ := json.Marshal(value)
				_ = r.Submit(host.Response{Connection: c.ID, Call: event.Call, Sequence: 1, Kind: "done", Payload: body})
			}
		}
	}()
	op, err := e.Prepare(ctx, policy.Settings{Scope: policy.System}, tool.Call{ID: "p", ExecutionID: "e", Name: "canvas", Arguments: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if effects.Load() != 0 || !op.Approval().Required {
		t.Fatal("prepare performed effects or skipped approval")
	}
	result, err := op.Execute(ctx, true)
	if err != nil || !result.Started || !result.Failed || result.Versions["canvas:one"] != "r2" || effects.Load() != 1 {
		t.Fatal(result, err, effects.Load())
	}
	if _, err := op.Execute(t.Context(), true); err == nil {
		t.Fatal("effect replayed")
	}
	stop()
	<-done
}

func TestStaleRevisionRetainsNoEffect(t *testing.T) {
	r := host.New()
	defer r.Close()
	c, _ := r.Register(host.Registration{Protocol: host.Protocol, App: "app", Version: "v1", Tools: []tool.Definition{{Name: "canvas", Description: "Save", Effect: policy.Change}}})
	e, _ := New(r, host.Context{App: "app", ToolVersion: "v1", Revision: "r1"})
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var cursor uint64
		for {
			events, err := r.Events(ctx, c.ID, cursor)
			if err != nil {
				return
			}
			for _, event := range events {
				cursor = event.Cursor
				var value any
				switch event.Kind {
				case "tool.prepare":
					var p PrepareRequest
					_ = host.Decode(event.Payload, &p)
					value = Prepared{Ref: event.Call, Binding: p.Binding, Revision: "r1", Approval: tool.Approval{Target: "canvas:one"}}
				case "tool.execute":
					var p ExecuteRequest
					_ = host.Decode(event.Payload, &p)
					value = Executed{Ref: p.Prepared.Ref, Binding: p.Prepared.Binding, Result: host.EncodeResult(tool.Result{Failed: true, Failure: &fault.Failure{Code: diag.StaleTarget, Detail: diag.Text(diag.HostConflict)}, Content: json.RawMessage(`{}`)})}
				default:
					continue
				}
				body, _ := json.Marshal(value)
				_ = r.Submit(host.Response{Connection: c.ID, Call: event.Call, Sequence: 1, Kind: "done", Payload: body})
			}
		}
	}()
	op, err := e.Prepare(ctx, policy.Settings{Scope: policy.System}, tool.Call{ID: "p", Name: "canvas", Arguments: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := op.Execute(ctx, true)
	if err != nil || result.Started || !result.Failed || result.Failure.Code != diag.StaleTarget {
		t.Fatal(result, err)
	}
	stop()
	<-done
}
