//go:build !tui

// Purpose: Exercise external Code Mode tools through policy, approval, persistence and HTTP host callbacks.
// Pattern: Production-composition end-to-end regression.
// Usage: go test -race -tags=server,godbus_no_tcp ./cmd/meca -run TestExternalHost.
// Related: cmd/meca/server_host_fixture_test.go, internal/host.
package main

import (
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/modeltest"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/provider/connection"
	models "github.com/keonho-kim/meca/internal/provider/external"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
	tools "github.com/keonho-kim/meca/internal/tools/external"
)

func TestExternalHostCodeMode(t *testing.T) {
	for _, allow := range []bool{true, false} {
		t.Run(map[bool]string{true: "approve", false: "deny"}[allow], func(t *testing.T) {
			var generations, effects atomic.Int32
			registration := host.Registration{Protocol: host.Protocol, App: "canvas-app", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "mock", Info: connection.ModelInfo{ID: "host-model", ContextWindow: 32768}, Tools: true, Streaming: true}}, Tools: []tool.Definition{{Name: "canvas_render", Description: "Save an app-owned canvas.", Effect: policy.Change, Parameters: []tool.Parameter{{Name: "text", Kind: tool.Text, Required: true, MaxBytes: 1024}}}}}
			plans := map[string]models.PrepareRequest{}
			f := newHostFixture(t, registration, func(e host.Envelope, emit func(string, any) error) error {
				switch e.Kind {
				case "model.prepare":
					var p models.PrepareRequest
					if err := host.Decode(e.Payload, &p); err != nil {
						return err
					}
					plans[e.Call] = p
					return emit("done", models.Prepared{Ref: e.Call, Budget: model.InputBudget{Window: 32768}, InputSource: "unknown"})
				case "model.generate":
					var p models.GenerateRequest
					if err := host.Decode(e.Payload, &p); err != nil {
						return err
					}
					request := plans[p.Ref].Request.Native()
					if len(request.Tools) != 1 || request.Tools[0].Name != "codemode" {
						t.Error("model tool contract changed")
					}
					if generations.Add(1) == 1 {
						return emit("done", host.EncodeEvent(model.Event{Done: true, ReasoningState: []byte("opaque-host-continuation"), Calls: modeltest.Calls([]tool.Call{{ID: "canvas", Name: "canvas_render", Arguments: json.RawMessage(`{"text":"hello"}`)}})}))
					}
					continuation := false
					for _, m := range request.Messages {
						continuation = continuation || string(m.ReasoningState) == "opaque-host-continuation"
					}
					if !continuation {
						t.Error("opaque continuation did not round trip through durable context")
					}
					found := false
					for _, m := range request.Messages {
						found = found || strings.Contains(m.Content, `"stored":true`)
					}
					if !found {
						t.Error("tool result did not reach the next model decision")
					}
					return emit("done", host.EncodeEvent(model.Event{Done: true, Delta: "Canvas saved"}))
				case "tool.prepare":
					var p tools.PrepareRequest
					if err := host.Decode(e.Payload, &p); err != nil {
						return err
					}
					return emit("done", tools.Prepared{Ref: "prepared-canvas", Binding: p.Binding, Revision: "r1", Approval: tool.Approval{Target: "canvas:one", Preview: "hello"}})
				case "tool.execute":
					var p tools.ExecuteRequest
					if err := host.Decode(e.Payload, &p); err != nil {
						return err
					}
					if !p.Approved {
						t.Error("unapproved execution")
					}
					effects.Add(1)
					return emit("done", tools.Executed{Ref: p.Prepared.Ref, Binding: p.Prepared.Binding, Result: host.EncodeResult(tool.Result{Content: json.RawMessage(`{"stored":true,"integer":9007199254740993}`), Summary: "saved", Started: true, Versions: map[string]string{"canvas:one": "r2"}})})
				}
				return nil
			})
			selected := f.command(t, &v1.Command{Operation: &v1.Command_SelectSession{SelectSession: &v1.SelectSession{Create: true}}}).GetState()
			if selected == nil {
				t.Fatal("missing session")
			}
			set := f.command(t, &v1.Command{Operation: &v1.Command_SetModel{SetModel: &v1.ModelRequest{SessionId: selected.Session.Id, Model: "host-model", External: &v1.HostReference{App: "canvas-app", Ref: "chat", Version: "v1"}}}})
			if set.GetError() != nil {
				t.Fatal(set.GetError())
			}
			input := &v1.StartRequest{SessionId: selected.Session.Id, Key: "host-code-test", Text: "Render hello on the canvas", HostContext: &v1.HostContext{App: "canvas-app", Revision: "r1", ToolVersion: "v1", ExternalOnly: true}}
			started := f.command(t, &v1.Command{Operation: &v1.Command_Start{Start: input}})
			task := started.GetTask()
			if task == nil {
				t.Fatal(started.GetError())
			}
			duplicate := f.command(t, &v1.Command{Operation: &v1.Command_Start{Start: input}})
			if duplicate.GetTask().GetId() != task.Id {
				t.Fatal("request replay changed task")
			}
			cursor := selected.Cursor
			finished := false
			approved := false
			for !finished {
				batch, err := f.app.Next(f.ctx, cursor)
				if err != nil {
					t.Fatal(err)
				}
				for _, event := range batch.Events {
					cursor = event.Cursor
					if event.Record.Kind == "approval_required" {
						approved = true
						if effects.Load() != 0 {
							t.Fatal("effect before approval")
						}
						if err := f.app.Approve(task.Id, event.ApprovalID, allow); err != nil {
							t.Fatal(err)
						}
					}
					finished = finished || event.Record.Kind == "request_finished"
				}
			}
			if !approved {
				t.Fatal("approval was bypassed")
			}
			if allow && (effects.Load() != 1 || generations.Load() != 2) || !allow && effects.Load() != 0 {
				t.Fatal("unexpected execution counts", effects.Load(), generations.Load())
			}
			input.HostContext.Revision = "different"
			conflict := f.command(t, &v1.Command{Operation: &v1.Command_Start{Start: input}})
			if conflict.GetError().GetCode() != "conflict" {
				t.Fatal("changed context reused request", conflict)
			}
			status, err := f.app.TaskStatus(f.ctx, task.Id)
			if err != nil || status.Persistence != "confirmed" {
				t.Fatal(status, err)
			}
			if allow && status.Status != "answered" {
				t.Fatal(status)
			}
			items, _, err := f.app.History(f.ctx, "", 0, 100)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				if strings.Contains(item.Message.Content, "prepared-canvas") {
					t.Fatal("temporary host ticket entered durable conversation")
				}
			}
		})
	}
}
