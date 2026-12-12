// Purpose: Drive task workers and ordered results through the terminal test harness.
// Pattern: Integration behavior tests.
// Usage: go test ./internal/tui/session.
// Related: internal/tui/session/tasks.go, internal/provider/protocol/request.go, internal/storage/sqlite/events.go.
package session

import (
	"testing"
)

func drainTask(t *testing.T, a *app) {
	t.Helper()
	for a.work.state.active() {
		select {
		case n := <-a.events:
			a.receive(n)
			if n.Done && n.Err != nil {
				t.Fatal(n.Err)
			}
		case <-a.ctx.Done():
			t.Fatal(a.ctx.Err())
		}
	}
}
