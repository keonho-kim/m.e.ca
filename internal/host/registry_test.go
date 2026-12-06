// Purpose: Verify ordered responses and connection fencing without replaying host effects.
// Pattern: Deterministic protocol contract tests.
// Usage: go test -race ./internal/host.
// Related: internal/host/registry.go, internal/host/calls.go.
package host

import (
	"context"
	"testing"
)

func TestOrderedResponsesAndReplacement(t *testing.T) {
	r := New()
	defer r.Close()
	c, err := r.Register(Registration{Protocol: Protocol, App: "test", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	call, err := r.Begin(t.Context(), c.ID, "tool.execute", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	event := Response{Connection: c.ID, Call: call.ID, Sequence: 1, Kind: "done", Payload: []byte(`{}`)}
	if err := r.Submit(event); err != nil {
		t.Fatal(err)
	}
	if err := r.Submit(event); err != nil {
		t.Fatal("identical retry rejected", err)
	}
	event.Payload = []byte(`{"different":true}`)
	if r.Submit(event) == nil {
		t.Fatal("changed retry accepted")
	}
	event.Sequence = 3
	if r.Submit(event) == nil {
		t.Fatal("gap accepted")
	}
	if _, err := call.Next(t.Context()); err != nil {
		t.Fatal(err)
	}
	call.Release()
	if _, err := r.Register(Registration{Protocol: Protocol, App: "test", Version: "v1"}); err == nil {
		t.Fatal("implicit replacement accepted")
	}
	if _, err := r.Register(Registration{Protocol: Protocol, App: "test", Version: "v2", Replace: c.ID}); err != nil {
		t.Fatal(err)
	}
	if r.Submit(event) == nil {
		t.Fatal("old connection accepted")
	}
}

func TestCancelledCallAndPrepareLifetime(t *testing.T) {
	r := New()
	defer r.Close()
	c, _ := r.Register(Registration{Protocol: Protocol, App: "test", Version: "v1"})
	ctx, cancel := context.WithCancel(t.Context())
	call, err := r.Begin(ctx, c.ID, "model.prepare", nil)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if _, err := call.Next(ctx); err == nil {
		t.Fatal("cancel ignored")
	}
	call.Release()
	events, err := r.Events(t.Context(), c.ID, 0)
	if err != nil || len(events) != 1 {
		t.Fatal(events, err)
	}
	if events[0].Kind != "cancel" {
		t.Fatal(events)
	}
}

func TestCallAndResponseBackpressureRelease(t *testing.T) {
	r := New()
	defer r.Close()
	connection, _ := r.Register(Registration{Protocol: Protocol, App: "capacity", Version: "v1"})
	var calls []*Call
	for range MaxCalls {
		call, err := r.Begin(t.Context(), connection.ID, "model.generate", []byte(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		calls = append(calls, call)
	}
	if _, err := r.Begin(t.Context(), connection.ID, "model.generate", nil); err == nil {
		t.Fatal("active call limit ignored")
	}
	call := calls[0]
	for sequence := uint64(1); sequence <= 8; sequence++ {
		if err := r.Submit(Response{Connection: connection.ID, Call: call.ID, Sequence: sequence, Kind: "event", Payload: []byte(`{}`)}); err != nil {
			t.Fatal(err)
		}
	}
	ninth := Response{Connection: connection.ID, Call: call.ID, Sequence: 9, Kind: "event", Payload: []byte(`{}`)}
	if r.Submit(ninth) == nil {
		t.Fatal("response queue limit ignored")
	}
	if _, err := call.Next(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := r.Submit(ninth); err != nil {
		t.Fatal("backpressure consumed the response sequence", err)
	}
	for _, call := range calls {
		call.Release()
	}
	if len(r.pending) != 0 || r.bytes != 0 {
		t.Fatal("released calls retained payload", len(r.pending), r.bytes)
	}
}

func TestRegistrationAcknowledgementRetry(t *testing.T) {
	r := New()
	defer r.Close()
	registration := Registration{Protocol: Protocol, App: "registration", Version: "v1", Key: "stable-registration-key"}
	first, err := r.Register(registration)
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.Register(registration)
	if err != nil || first.ID != second.ID {
		t.Fatal("lost registration acknowledgement created another connection", second, err)
	}
	registration.Version = "different"
	if _, err := r.Register(registration); err == nil {
		t.Fatal("changed registration reused its key")
	}
}

func TestExecutionHostDetachStopsNewCallsAndAllowsPartialCollection(t *testing.T) {
	r := New()
	defer r.Close()
	connection, _ := r.Register(Registration{Protocol: Protocol, App: "detach", Version: "v1"})
	detach, err := r.Subscribe(connection.ID)
	if err != nil {
		t.Fatal(err)
	}
	call, err := r.Begin(t.Context(), connection.ID, "tool.execute", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer call.Release()
	detach()
	if _, err := call.Next(t.Context()); err == nil {
		t.Fatal("execution host loss was hidden")
	}
	if _, err := r.Begin(t.Context(), connection.ID, "model.generate", nil); err == nil {
		t.Fatal("new execution started on a detached host")
	}
	if err := r.Submit(Response{Connection: connection.ID, Call: call.ID, Sequence: 1, Kind: "done", Payload: []byte(`{"partial":true}`)}); err != nil {
		t.Fatal("late actual result rejected", err)
	}
	if _, err := call.Next(t.Context()); err != nil {
		t.Fatal("partial result was not collected", err)
	}
	call.Release()
	unsubscribe, err := r.Subscribe(connection.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer unsubscribe()
	replayCtx, cancel := context.WithCancel(t.Context())
	cancel()
	if events, _ := r.Events(replayCtx, connection.ID, 0); len(events) != 0 {
		t.Fatal("completed effect was redelivered", events)
	}
}
