// Purpose: Verify invalid tool plans cannot retain recognized host preparation resources.
// Pattern: Observable rejection and cleanup contract.
// Usage: go test -race ./internal/tools/external -run TestRejectedPreparation.
// Related: internal/tools/external/executor.go, internal/host/delivery.go.
package external

import (
	"context"
	"encoding/json"
	"testing"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/policy"
)

func TestRejectedPreparationReleasesToolTicket(t *testing.T) {
	for _, payload := range []string{
		`{"Ref":"ticket","Binding":"wrong","Revision":"v1","Approval":{"Target":"canvas:one"}}`,
		`{"Ref":"ticket","Unexpected":true}`,
	} {
		t.Run(payload, func(t *testing.T) {
			r := host.New()
			defer r.Close()
			c, err := r.Register(host.Registration{Protocol: host.Protocol, App: "app", Version: "v1", Tools: []tool.Definition{{Name: "canvas", Description: "Save canvas", Effect: policy.Change}}})
			if err != nil {
				t.Fatal(err)
			}
			e, err := New(r, host.Context{App: "app", ToolVersion: "v1", Revision: "r1"})
			if err != nil {
				t.Fatal(err)
			}
			finished := make(chan error, 1)
			done := make(chan struct{})
			go func() {
				defer close(done)
				_, err := e.Prepare(t.Context(), policy.Settings{Scope: policy.System}, tool.Call{ID: "call", Name: "canvas", Arguments: json.RawMessage(`{}`)})
				finished <- err
			}()
			defer func() { r.Close(); <-done }()
			events, err := r.Events(t.Context(), c.ID, 0)
			if err != nil || len(events) != 1 {
				t.Fatal(events, err)
			}
			if err := r.Submit(host.Response{Connection: c.ID, Call: events[0].Call, Sequence: 1, Kind: "done", Payload: []byte(payload)}); err != nil {
				t.Fatal(err)
			}
			if err := <-finished; err == nil {
				t.Fatal("invalid plan was accepted")
			}
			cancelled, cancel := context.WithCancel(t.Context())
			cancel()
			cleanup, _ := r.Events(cancelled, c.ID, events[0].Cursor)
			if len(cleanup) != 1 || cleanup[0].Kind != "release" || cleanup[0].Call != "ticket" {
				t.Fatal("rejected tool preparation leaked its ticket", cleanup)
			}
		})
	}
}
