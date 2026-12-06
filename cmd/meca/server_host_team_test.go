//go:build !tui

// Purpose: Run cooperative peers with isolated external model preparations and non-file host effects.
// Pattern: Production team lifecycle acceptance over HTTP callbacks.
// Usage: go test -race -tags=server,godbus_no_tcp ./cmd/meca -run TestExternalHostTeam.
// Related: cmd/meca/team_test.go, internal/tools/team/external.go.
package main

import (
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/provider/connection"
	models "github.com/keonho-kim/meca/internal/provider/external"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
	tools "github.com/keonho-kim/meca/internal/tools/external"
)

func TestExternalHostTeam(t *testing.T) {
	scripted := &teamModel{steps: map[string]int{}}
	preparations := map[string]models.PrepareRequest{}
	peers := map[string]string{}
	var effects atomic.Int32
	registration := host.Registration{Protocol: host.Protocol, App: "team-app", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "mock", Info: connection.ModelInfo{ID: "team-host"}, Tools: true}}, Tools: []tool.Definition{{Name: "canvas_render", Description: "Save app contribution", Effect: policy.Change}}}
	for _, name := range []string{"reason", "path", "content", "command"} {
		registration.Tools[0].Parameters = append(registration.Tools[0].Parameters, tool.Parameter{Name: name, Kind: tool.Text, MaxBytes: 4096})
	}
	f := newHostFixture(t, registration, func(e host.Envelope, emit func(string, any) error) error {
		switch e.Kind {
		case "model.prepare":
			var input models.PrepareRequest
			if err := host.Decode(e.Payload, &input); err != nil {
				return err
			}
			preparations[e.Call] = input
			if e.Scope.Agent != "" {
				if previous := peers[e.Scope.Agent]; previous != "" && previous != e.Scope.Session {
					t.Error("peer session changed")
				}
				peers[e.Scope.Agent] = e.Scope.Session
			}
			return emit("done", models.Prepared{Ref: e.Call})
		case "model.generate":
			var input models.GenerateRequest
			if err := host.Decode(e.Payload, &input); err != nil {
				return err
			}
			return scripted.Generate(t.Context(), preparations[input.Ref].Request.Native(), func(event model.Event) error {
				for i, call := range event.Calls {
					var args struct {
						Code string `json:"code"`
					}
					if err := json.Unmarshal(call.Arguments, &args); err != nil {
						return err
					}
					args.Code = strings.ReplaceAll(args.Code, `tools["write_file"]`, `tools["canvas_render"]`)
					args.Code = strings.ReplaceAll(args.Code, `tools["execute_command"]`, `tools["canvas_render"]`)
					event.Calls[i].Arguments, _ = json.Marshal(args)
				}
				kind := "event"
				if event.Done {
					kind = "done"
				}
				return emit(kind, host.EncodeEvent(event))
			})
		case "tool.prepare":
			var p tools.PrepareRequest
			if err := host.Decode(e.Payload, &p); err != nil {
				return err
			}
			return emit("done", tools.Prepared{Ref: e.Call, Binding: p.Binding, Revision: "r1", Approval: tool.Approval{Target: "canvas:" + e.Scope.Agent}})
		case "tool.execute":
			var p tools.ExecuteRequest
			if err := host.Decode(e.Payload, &p); err != nil {
				return err
			}
			effects.Add(1)
			return emit("done", tools.Executed{Ref: p.Prepared.Ref, Binding: p.Prepared.Binding, Result: host.EncodeResult(tool.Result{Started: true, Content: json.RawMessage(`{"saved":true}`), Summary: "Saved peer canvas"})})
		}
		return nil
	})
	state := f.command(t, &v1.Command{Operation: &v1.Command_SelectSession{SelectSession: &v1.SelectSession{Create: true}}}).GetState()
	if state == nil {
		t.Fatal("missing session")
	}
	if reply := f.command(t, &v1.Command{Operation: &v1.Command_SetModel{SetModel: &v1.ModelRequest{SessionId: state.Session.Id, External: &v1.HostReference{App: "team-app", Ref: "chat", Version: "v1"}}}}); reply.GetError() != nil {
		t.Fatal(reply.GetError())
	}
	enabled := true
	if reply := f.command(t, &v1.Command{Operation: &v1.Command_SetSettings{SetSettings: &v1.SettingsRequest{SessionId: state.Session.Id, Team: &enabled}}}); reply.GetError() != nil {
		t.Fatal(reply.GetError())
	}
	start := f.command(t, &v1.Command{Operation: &v1.Command_Start{Start: &v1.StartRequest{SessionId: state.Session.Id, Key: "team-host-task", Text: "Create independent app contributions", HostContext: &v1.HostContext{App: "team-app", Revision: "r1", ToolVersion: "v1", ExternalOnly: true}}}})
	if start.GetTask() == nil {
		t.Fatal(start.GetError())
	}
	cursor := state.Cursor
	for {
		batch, err := f.app.Next(f.ctx, cursor)
		if err != nil {
			t.Fatal(err)
		}
		finished := false
		for _, event := range batch.Events {
			cursor = event.Cursor
			if event.Record.Kind == "approval_required" {
				if err := f.app.Approve(start.GetTask().Id, event.ApprovalID, true); err != nil {
					t.Fatal(err)
				}
			}
			finished = finished || event.Record.Kind == "request_finished"
		}
		if finished {
			break
		}
	}
	status, err := f.app.TaskStatus(f.ctx, start.GetTask().Id)
	if err != nil || status.Status != "answered" || effects.Load() < 2 {
		t.Fatal(status, err, effects.Load())
	}
	// Inspect host-owned maps only after the engine has joined every peer callback.
	if len(peers) < 2 {
		t.Fatal("peers did not receive separate host scopes", peers)
	}
}
