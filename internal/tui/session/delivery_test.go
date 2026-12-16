// Purpose: Verify stream snapshots do not crowd out ordered terminal notifications.
// Pattern: Deterministic event delivery regression tests.
// Usage: go test -race ./internal/tui/session -run TestStreamDelivery.
// Related: internal/tui/session/events.go, internal/tui/session/delivery.go.
package session

import (
	"context"
	"sync"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestStreamDeliveryPreservesBoundariesAndReleasesSnapshots(t *testing.T) {
	a := &app{events: make(chan notice, 64)}
	delivery := runtimeDelivery{}
	ctx := context.Background()
	for _, kind := range []string{"stream", "stream", "retry", "stream", "usage", "thinking", "response"} {
		event := &runrecord.Event{Kind: kind, Text: kind}
		var err error
		if kind == "stream" {
			err = delivery.stream(ctx, a.events, *event)
		} else {
			err = delivery.post(ctx, a.events, notice{Event: event})
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	expected := []string{"stream", "retry", "stream", "usage", "thinking", "response"}
	if len(a.events) != len(expected) {
		t.Fatalf("received %d events, want %d", len(a.events), len(expected))
	}
	for _, kind := range expected {
		n := <-a.events
		event := n.Event
		if n.Stream != nil {
			event = n.Stream.take()
			if n.Stream.take() != nil {
				t.Fatal("consumed snapshot retained")
			}
		}
		if event == nil || event.Kind != kind {
			t.Fatalf("want %s; got %+v", kind, event)
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	if err := delivery.stream(ctx, a.events, runrecord.Event{Kind: "stream"}); err == nil || len(a.events) != 0 {
		t.Fatal("cancelled delivery retained a snapshot")
	}
}

func TestStreamDeliveryConcurrentConsumption(t *testing.T) {
	a := &app{events: make(chan notice, 64)}
	delivery := runtimeDelivery{}
	var consumer sync.WaitGroup
	var last string
	consumer.Go(func() {
		for n := range a.events {
			if n.Stream != nil {
				if event := n.Stream.take(); event != nil {
					last = event.Text
				}
			}
		}
	})
	for _, text := range []string{"start", "progress", "complete"} {
		if err := delivery.stream(t.Context(), a.events, runrecord.Event{Kind: "stream", Text: text}); err != nil {
			t.Error(err)
			break
		}
	}
	close(a.events)
	consumer.Wait()
	if last != "complete" {
		t.Fatalf("last delivered text = %q", last)
	}
}
