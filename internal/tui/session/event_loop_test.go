// Purpose: Verify queued paste and keyboard input reach the editor intact.
// Pattern: Virtual terminal event-loop test.
// Usage: go test ./internal/tui/session -run TestEventLoopPaste.
// Related: internal/tui/session/event_loop.go, internal/tui/session/paste.go.
package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
)

func TestEventLoopPastePreservesUnicode(t *testing.T) {
	a := screenFixture(t)
	screen := a.screen
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	defer cancel()
	a.ctx = ctx
	text := strings.Repeat("한글 a\u0301 👩‍💻 ", 100)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		send := func(event tcell.Event) bool {
			select {
			case screen.EventQ() <- event:
				return true
			case <-ctx.Done():
				return false
			}
		}
		if !send(tcell.NewEventPaste(true)) {
			return
		}
		for _, r := range text {
			if !send(tcell.NewEventKey(tcell.KeyRune, string(r), 0)) {
				return
			}
		}
		if !send(tcell.NewEventPaste(false)) {
			return
		}
		send(tcell.NewEventKey(tcell.KeyCtrlC, "", 0))
	}()
	if err := a.loop(); err != nil {
		t.Fatal(err)
	}
	<-finished
	if ctx.Err() == context.DeadlineExceeded || a.compose.editor.String() != text {
		t.Fatalf("paste was lost or input queue stalled: error=%v bytes=%d want=%d", ctx.Err(), len(a.compose.editor.String()), len(text))
	}
}

func TestTerminalBatchPreservesQueuedRemainder(t *testing.T) {
	a := screenFixture(t)
	queue := make(chan tcell.Event, 64)
	for range 40 {
		queue <- tcell.NewEventKey(tcell.KeyRune, "x", 0)
	}
	for len(queue) > 0 {
		if err := a.terminalBatch(<-queue, queue); err != nil {
			t.Fatal(err)
		}
	}
	if a.compose.editor.String() != strings.Repeat("x", 40) {
		t.Fatal("remaining input was not processed")
	}
}
