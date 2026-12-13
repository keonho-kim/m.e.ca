//go:build !tui

// Purpose: Exercise the unchanged compaction controller and request-only app instructions through an external model.
// Pattern: Durable multi-request acceptance with a deterministic host.
// Usage: go test -tags=server,godbus_no_tcp ./cmd/meca -run TestExternalHostCompaction.
// Related: internal/agent/compact/controller.go, cmd/meca/server_host_fixture_test.go.
package main

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/host/hosttest"
	"github.com/keonho-kim/meca/internal/provider/connection"
	models "github.com/keonho-kim/meca/internal/provider/external"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
)

func TestExternalHostCompaction(t *testing.T) {
	preparations := map[string]models.PrepareRequest{}
	var answers, compactions atomic.Int32
	f := newHostFixture(t, host.Registration{Protocol: host.Protocol, App: "memory", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "synthetic", Info: connection.ModelInfo{ID: "memory-model", ContextWindow: 32768}, Tools: true}}}, func(e host.Envelope, emit func(string, any) error) error {
		switch e.Kind {
		case "model.prepare":
			var p models.PrepareRequest
			if err := host.Decode(e.Payload, &p); err != nil {
				return err
			}
			preparations[e.Call] = p
			return emit("done", models.Prepared{Ref: e.Call, Budget: model.InputBudget{Window: 32768}})
		case "model.generate":
			var p models.GenerateRequest
			if err := host.Decode(e.Payload, &p); err != nil {
				return err
			}
			request := preparations[p.Ref].Request.Native()
			if len(request.Tools) == 0 {
				compactions.Add(1)
				return emit("done", hosttest.EncodeEvent(model.Event{Done: true, Delta: "## Retained context\nThe user supplied synthetic memory records; preserve their requested conclusions and continue from the latest request."}))
			}
			index := answers.Add(1)
			hasInstruction := strings.Contains(request.Messages[0].Content, "REQUEST_ONLY_SENTINEL")
			if index == 1 && !hasInstruction || index > 1 && hasInstruction {
				t.Error("app instructions crossed their request boundary", index)
			}
			return emit("done", hosttest.EncodeEvent(model.Event{Done: true, Delta: fmt.Sprintf("Recorded synthetic fact %d.", index)}))
		}
		return nil
	})
	state := f.command(t, &v1.Command{Operation: &v1.Command_SelectSession{SelectSession: &v1.SelectSession{Create: true}}}).GetState()
	if reply := f.command(t, &v1.Command{Operation: &v1.Command_SetModel{SetModel: &v1.ModelRequest{SessionId: state.Session.Id, External: &v1.HostReference{App: "memory", Ref: "chat", Version: "v1"}}}}); reply.GetError() != nil {
		t.Fatal(reply.GetError())
	}
	cursor := state.Cursor
	for index := 0; index < 9; index++ {
		input := &v1.StartRequest{SessionId: state.Session.Id, Key: fmt.Sprintf("memory-request-%d", index), Text: fmt.Sprintf("Remember synthetic fact %d for this test.", index)}
		if index == 0 {
			input.HostContext = &v1.HostContext{App: "memory", Revision: "r1", Instructions: "REQUEST_ONLY_SENTINEL"}
		}
		if index == 8 {
			input.Text = "!compact"
		}
		reply := f.command(t, &v1.Command{Operation: &v1.Command_Start{Start: input}})
		if reply.GetTask() == nil {
			t.Fatal(reply.GetError())
		}
		for {
			batch, err := f.app.Next(f.ctx, cursor)
			if err != nil {
				t.Fatal(err)
			}
			done := false
			for _, event := range batch.Events {
				cursor = event.Cursor
				done = done || event.Record.Kind == "request_finished"
			}
			if done {
				break
			}
		}
		status, err := f.app.TaskStatus(f.ctx, reply.GetTask().Id)
		if err != nil || status.Status != "answered" || status.Persistence != "confirmed" {
			t.Fatal(status, err)
		}
	}
	if compactions.Load() != 1 || answers.Load() != 8 {
		t.Fatal("existing compaction model path was not used", compactions.Load(), answers.Load())
	}
}
