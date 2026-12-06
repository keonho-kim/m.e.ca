// Purpose: Verify rejected model preparation releases any recognized host-owned ticket.
// Pattern: Controlled preparation response and observable cleanup contract.
// Usage: go test -race ./internal/provider/external -run TestRejectedPreparation.
// Related: internal/provider/external/generator.go, internal/host/delivery.go.
package external

import (
	"context"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/provider/connection"
)

func TestRejectedPreparationReleasesModelTicket(t *testing.T) {
	for _, payload := range []string{
		`{"Ref":"ticket","Budget":{"InputTokens":-1}}`,
		`{"Ref":"ticket","Unexpected":true}`,
	} {
		t.Run(payload, func(t *testing.T) {
			r := host.New()
			defer r.Close()
			c, err := r.Register(host.Registration{Protocol: host.Protocol, App: "model", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "fixture", Info: connection.ModelInfo{ID: "model"}}}})
			if err != nil {
				t.Fatal(err)
			}
			s, err := r.Selection(connection.ExternalRef{App: "model", Ref: "chat", Version: "v1"})
			if err != nil {
				t.Fatal(err)
			}
			g, err := New(r, s)
			if err != nil {
				t.Fatal(err)
			}
			defer g.Close()
			finished := make(chan error, 1)
			done := make(chan struct{})
			go func() {
				defer close(done)
				_, err := g.Prepare(t.Context(), model.Request{ModelID: "model"})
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
				t.Fatal("invalid preparation was accepted")
			}
			cancelled, cancel := context.WithCancel(t.Context())
			cancel()
			cleanup, _ := r.Events(cancelled, c.ID, events[0].Cursor)
			if len(cleanup) != 1 || cleanup[0].Kind != "release" || cleanup[0].Call != "ticket" {
				t.Fatal("rejected model preparation leaked its ticket", cleanup)
			}
		})
	}
}
