// Purpose: Verify shutdown, release and replay eviction preserve call lifetime contracts.
// Pattern: Deterministic concurrent lifecycle tests with virtual scheduling.
// Usage: go test -race ./internal/host -run 'TestClose|TestCompletedReplay'.
// Related: internal/host/calls.go, internal/host/delivery.go, internal/host/effects.go.
package host

import (
	"context"
	"testing"
	"testing/synctest"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func TestCloseWakesCallAndEventReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New()
		defer r.Close()
		c, err := r.Register(Registration{Protocol: Protocol, App: "lifetime", Version: "v1"})
		if err != nil {
			t.Fatal(err)
		}
		call, err := r.Begin(t.Context(), c.ID, "model.generate", nil)
		if err != nil {
			t.Fatal(err)
		}
		events, err := r.Events(t.Context(), c.ID, 0)
		if err != nil || len(events) != 1 {
			t.Fatal(events, err)
		}
		results := make(chan error, 2)
		go func() { _, err := call.Next(t.Context()); results <- err }()
		go func() { _, err := r.Events(t.Context(), c.ID, events[0].Cursor); results <- err }()
		synctest.Wait()
		r.Close()
		for range 2 {
			if err := <-results; fault.Code(err) != diag.Unavailable {
				t.Fatal("shutdown failed to release a reader", err)
			}
		}
		call.Release()
	})
}

func TestCloseWakesEffectAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New()
		defer r.Close()
		release, err := r.AcquireEffect(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		waiting, cancel := context.WithCancel(t.Context())
		defer cancel()
		result := make(chan error, 1)
		go func() {
			release, err := r.AcquireEffect(waiting)
			if release != nil {
				release()
			}
			result <- err
		}()
		synctest.Wait()
		r.Close()
		synctest.Wait()
		select {
		case err := <-result:
			if fault.Code(err) != diag.Unavailable {
				t.Fatal("closed admission returned a permit", err)
			}
		default:
			cancel()
			<-result
			t.Fatal("shutdown retained an effect-admission waiter")
		}
		if release, err := r.AcquireEffect(t.Context()); release != nil || fault.Code(err) != diag.Unavailable {
			t.Fatal("closed registry accepted another effect", err)
		}
	})
}

func TestCompletedReplayWindowEvictsOnlyOldIdentities(t *testing.T) {
	r := New()
	defer r.Close()
	c, err := r.Register(Registration{Protocol: Protocol, App: "replay", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	var first, last Response
	for i := range 129 {
		call, err := r.Begin(t.Context(), c.ID, "model.generate", nil)
		if err != nil {
			t.Fatal(err)
		}
		event := Response{Connection: c.ID, Call: call.ID, Sequence: 1, Kind: "done"}
		if i == 0 {
			first = event
		}
		last = event
		if err := r.Submit(event); err != nil {
			t.Fatal(err)
		}
		call.Release()
	}
	if r.Submit(first) == nil {
		t.Fatal("evicted identity was accepted")
	}
	if err := r.Submit(last); err != nil {
		t.Fatal("latest completed identity was discarded", err)
	}
	last.Kind = "failed"
	if err := r.Submit(last); err == nil {
		t.Fatal("changed completion kind was accepted as a retry")
	}
}
