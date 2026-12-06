// Purpose: Verify released calls leave no hidden payload or response-queue references.
// Pattern: Resource ownership regression tests with explicit garbage collection.
// Usage: go test -race ./internal/host -run 'TestReleased|TestClosed|TestResponseBytes'.
// Related: internal/host/registry.go, internal/host/calls.go.
package host

import (
	"runtime"
	"testing"
	"weak"
)

func releasedPayload(t *testing.T, r *Registry, connection string) weak.Pointer[byte] {
	t.Helper()
	for range 2048 {
		r.Notify(connection, "release", "old-preparation")
	}
	payload := make([]byte, 16<<20)
	pointer := weak.Make(&payload[0])
	call, err := r.Begin(t.Context(), connection, "model.prepare", payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Submit(Response{Connection: connection, Call: call.ID, Sequence: 1, Kind: "done"}); err != nil {
		t.Fatal(err)
	}
	call.Release()
	return pointer
}

func TestReleasedReplayPayloadIsCollectible(t *testing.T) {
	r := New()
	defer r.Close()
	c, err := r.Register(Registration{Protocol: Protocol, App: "retention", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	pointer := releasedPayload(t, r, c.ID)
	runtime.GC()
	if pointer.Value() != nil {
		t.Fatal("released input remains reachable after event-window rollover")
	}
	if r.bytes != 0 {
		t.Fatalf("released payload reservation: %d", r.bytes)
	}
	runtime.KeepAlive(r)
}

func TestResponseBytesIgnoreEmptySliceRepresentation(t *testing.T) {
	r := New()
	defer r.Close()
	c, err := r.Register(Registration{Protocol: Protocol, App: "response", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	call, err := r.Begin(t.Context(), c.ID, "model.generate", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer call.Release()
	event := Response{Connection: c.ID, Call: call.ID, Sequence: 1, Kind: "done"}
	if err := r.Submit(event); err != nil {
		t.Fatal(err)
	}
	event.Payload = []byte{}
	if err := r.Submit(event); err != nil {
		t.Fatal("identical wire bytes were rejected after an empty-payload retry", err)
	}
	call.Release()
	if err := r.Submit(event); err != nil {
		t.Fatal("completed-call retry lost its byte identity", err)
	}
}

func closedResponse(t *testing.T, r *Registry, id string) (*Call, weak.Pointer[byte]) {
	t.Helper()
	call, err := r.Begin(t.Context(), id, "model.generate", nil)
	if err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, 4<<20)
	pointer := weak.Make(&payload[0])
	if err := r.Submit(Response{Connection: id, Call: call.ID, Sequence: 1, Kind: "event", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	r.Close()
	return call, pointer
}

func TestClosedRegistryDropsUnconsumedResponses(t *testing.T) {
	r := New()
	defer r.Close()
	c, err := r.Register(Registration{Protocol: Protocol, App: "close", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	call, pointer := closedResponse(t, r, c.ID)
	runtime.GC()
	if pointer.Value() != nil || r.bytes != 0 {
		t.Fatal("closed registry retained an unconsumed response")
	}
	call.Release()
	runtime.KeepAlive(call)
}
