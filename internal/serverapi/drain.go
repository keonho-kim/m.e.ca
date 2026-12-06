// Purpose: Admit only existing host delivery while the composition root joins engine shutdown.
// Pattern: Transport drain boundary.
// Usage: ListenAndServe enters drain before invoking the explicitly owned engine cleanup callback.
// Related: internal/serverapi/network.go, cmd/meca/server.go.
package serverapi

import (
	"net/http"
	"strings"
)

func (t *Transport) beginDrain() { t.mu.Lock(); t.draining = true; t.mu.Unlock() }
func hostDrainRequest(r *http.Request) bool {
	if r.Method == http.MethodGet && r.URL.Path == "/v1/host/events" {
		return true
	}
	if r.Method != http.MethodPost {
		return false
	}
	return strings.HasPrefix(r.URL.Path, "/v1/host/calls/") && strings.HasSuffix(r.URL.Path, "/events") || r.URL.Path == "/meca.v1.HostService/RespondHost" || r.URL.Path == "/meca.v1.HostService/WatchHost"
}
