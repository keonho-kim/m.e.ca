// Purpose: Cancel connection diagnostics and reject results from superseded setup requests.
// Pattern: Worker lifecycle boundary.
// Usage: Esc cancels setup; receive checks the request identity before adopting a client.
// Related: internal/tui/session/model.go, internal/tui/session/model_form_setup.go, internal/tui/session/events.go.
package session

import (
	"context"
)

func (a *app) interruptSetup() {
	if a.work.cancel == nil {
		return
	}
	a.work.state.stop()
	a.work.cancel()
	a.stopElapsed()
	a.page = "chat"
	a.status = ""
	a.stopNotice = a.language.Text("Cancelling connection and cleaning up")
}

func (a *app) setupResult(n *notice) bool {
	if n.Commit != nil && (n.Commit.Selection.Model != "" || n.Commit.Uncertain) {
		return true
	}
	if n.SetupRevision == 0 {
		return true
	}
	if n.SetupRevision != a.connection.setupRevision || a.work.state.stopping() {
		if n.Client != nil && n.Client != a.connection.client {
			n.Client.Close()
		}
		n.Client, n.Selection, n.Models, n.credential = nil, nil, nil, ""
		if n.SetupRevision != a.connection.setupRevision {
			return false
		}
		n.Err = context.Canceled
	}
	return true
}
