// Purpose: Verify the memory display updates without losing streamed output and stops on exit.
// Pattern: Event-loop behavior tests with virtual time and atomic observations.
// Usage: go test ./internal/tui/session -run TestMemoryClock.
// Related: internal/tui/session/event_loop.go, internal/tui/session/memory_usage.go, internal/tui/session/command_activity.go.
package session

import (
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gdamore/tcell/v3"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestMemoryClockStopsOnExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := screenFixture(t)
		var calls atomic.Int64
		a.memory.read = func() (uint64, error) { return uint64(calls.Add(1)) << 20, nil }
		done := make(chan error, 1)
		go func() { done <- a.loop() }()
		synctest.Wait()
		time.Sleep(time.Second)
		synctest.Wait()
		if !strings.Contains(screenLine(a.screen, 0, 80), "MiB") {
			t.Fatal("missing memory reading")
		}
		a.screen.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlC, "", 0)
		synctest.Wait()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		stopped := calls.Load()
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if calls.Load() != stopped {
			t.Fatal("sampling continued after the event loop closed")
		}
	})
}

func TestMemoryClockPreservesPendingStreamFrame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := screenFixture(t)
		var calls atomic.Int64
		a.memory.read = func() (uint64, error) { return uint64(calls.Add(1)) << 20, nil }
		a.work.state = workerSetup
		a.startElapsed()
		done := make(chan error, 1)
		go func() { done <- a.loop() }()
		synctest.Wait()
		// These virtual offsets place the memory tick inside a coalesced stream frame.
		time.Sleep(245 * time.Millisecond)
		synctest.Wait()
		a.events <- notice{Event: &runrecord.Event{Kind: "stream", Text: "first text"}}
		synctest.Wait()
		time.Sleep(4 * time.Millisecond)
		a.events <- notice{Event: &runrecord.Event{Kind: "stream", Text: "latest text"}}
		synctest.Wait()
		time.Sleep(21 * time.Millisecond)
		synctest.Wait()
		if got := screenLine(a.screen, 1, 80); !strings.Contains(got, "latest text") {
			t.Fatalf("memory-only refresh dropped the pending body update: %q", got)
		}
		if calls.Load() < 2 {
			t.Fatal("the pending frame did not overlap a memory sample")
		}
		a.screen.EventQ() <- tcell.NewEventKey(tcell.KeyCtrlC, "", 0)
		synctest.Wait()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}
