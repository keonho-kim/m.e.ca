// Purpose: Verify an active command retains admission through archival.
// Pattern: Registry lifecycle tests.
// Usage: Process tests use owned synthetic jobs without launching subprocesses.
// Related: internal/tools/local/process/command_control.go, internal/tools/local/commands.go.
package process

import (
	"testing"
)

func TestActiveCommandRemainsActiveThroughArchival(t *testing.T) {
	done := make(chan struct{})
	r := &Registry{jobs: map[string]*job{"command": {state: State{ID: "command", Status: "exited"}, done: done}}}
	if id := r.ActiveID(); id != "command" {
		t.Fatal("terminal status released admission before archival completed", id)
	}
	close(done)
	if id := r.ActiveID(); id != "" {
		t.Fatal("settled command remained active", id)
	}
}
