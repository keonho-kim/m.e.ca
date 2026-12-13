// Purpose: Verify preparation ownership, stream ordering and run isolation through a controlled host.
// Pattern: Model-adapter contract tests over the real call registry.
// Usage: go test -race ./internal/provider/external.
// Related: internal/provider/external/generator.go, internal/host/registry.go.
package external

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/host/hosttest"
	"github.com/keonho-kim/meca/internal/provider/connection"
)

func TestPreparedLifetimeAndRunIsolation(t *testing.T) {
	r := host.New()
	defer r.Close()
	c, err := r.Register(host.Registration{Protocol: host.Protocol, App: "model", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "test", Info: connection.ModelInfo{ID: "model"}, Tools: true}}})
	if err != nil {
		t.Fatal(err)
	}
	selected, _ := r.Selection(connection.ExternalRef{App: "model", Ref: "chat", Version: "v1"})
	g, err := New(r, selected)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var generates, releases atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		var cursor uint64
		for {
			events, err := r.Events(ctx, c.ID, cursor)
			if err != nil {
				return
			}
			for _, e := range events {
				cursor = e.Cursor
				switch e.Kind {
				case "release":
					releases.Add(1)
				case "model.prepare":
					body, _ := json.Marshal(Prepared{Ref: e.Call, Budget: model.InputBudget{Window: 8192, InputTokens: 200}, InputSource: "estimate"})
					_ = r.Submit(host.Response{Connection: c.ID, Call: e.Call, Sequence: 1, Kind: "done", Payload: body})
				case "model.generate":
					generates.Add(1)
					for i, event := range []model.Event{{Delta: "old", Streaming: true}, {Retry: &model.Retry{Attempt: 2, MaxAttempts: 2}}, {Delta: "new", ReplaceOutput: true, Done: true}} {
						body, _ := json.Marshal(hosttest.EncodeEvent(event))
						kind := "event"
						if event.Done {
							kind = "done"
						}
						_ = r.Submit(host.Response{Connection: c.ID, Call: e.Call, Sequence: uint64(i + 1), Kind: kind, Payload: body})
					}
				}
			}
		}
	}()
	first, releaseFirst := g.NewRunGenerator()
	second, releaseSecond := g.NewRunGenerator()
	prepareCtx, cancel := context.WithCancel(ctx)
	p, err := first.(interface {
		Prepare(context.Context, model.Request) (model.PreparedGeneration, error)
	}).Prepare(prepareCtx, model.Request{ModelID: "model"})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if generates.Load() != 0 || p.Budget.InputTokens != 0 {
		t.Fatal("preparation generated or mislabeled an estimate")
	}
	other, err := second.(interface {
		Prepare(context.Context, model.Request) (model.PreparedGeneration, error)
	}).Prepare(ctx, model.Request{ModelID: "model"})
	if err != nil {
		t.Fatal(err)
	}
	var events []model.Event
	if err := p.Send(ctx, func(e model.Event) error { events = append(events, e); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[1].Retry == nil || !events[2].ReplaceOutput || !events[2].Done {
		t.Fatal(events)
	}
	if err := p.Send(ctx, func(model.Event) error { return nil }); err == nil {
		t.Fatal("prepared generation reused")
	}
	if err := other.Send(ctx, func(model.Event) error { return nil }); err != nil {
		t.Fatal("other run invalidated", err)
	}
	releaseFirst()
	releaseSecond()
	stop()
	<-done
}

func TestIncompleteCallsAreRejected(t *testing.T) {
	r := host.New()
	defer r.Close()
	c, _ := r.Register(host.Registration{Protocol: host.Protocol, App: "model", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "test", Info: connection.ModelInfo{ID: "model"}, Tools: true}}})
	s, _ := r.Selection(connection.ExternalRef{App: "model", Ref: "chat", Version: "v1"})
	g, _ := New(r, s)
	defer g.Close()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var cursor uint64
		for {
			events, err := r.Events(ctx, c.ID, cursor)
			if err != nil {
				return
			}
			for _, e := range events {
				cursor = e.Cursor
				var payload any
				kind := "done"
				switch e.Kind {
				case "model.prepare":
					payload = Prepared{Ref: e.Call}
				case "model.generate":
					kind = "event"
					payload = hosttest.EncodeEvent(model.Event{Calls: []tool.Call{{ID: "p", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 1"}`)}}})
				default:
					continue
				}
				body, _ := json.Marshal(payload)
				_ = r.Submit(host.Response{Connection: c.ID, Call: e.Call, Sequence: 1, Kind: kind, Payload: body})
			}
		}
	}()
	if err := g.Generate(ctx, model.Request{ModelID: "model"}, func(model.Event) error { t.Error("incomplete call emitted"); return nil }); err == nil {
		t.Fatal("incomplete call accepted")
	}
	stop()
	<-done
}
