//go:build !tui

// Purpose: Preserve external selection/history after connection loss without reconnecting or replaying work.
// Pattern: Session-resource restoration acceptance.
// Usage: go test -tags=server,godbus_no_tcp ./cmd/meca -run TestExternalHostRestore.
// Related: cmd/meca/server_host_fixture_test.go, internal/storage/sqlite/selection.go.
package main

import (
	"testing"

	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/provider/connection"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
)

func TestExternalHostRestore(t *testing.T) {
	f := newHostFixture(t, host.Registration{Protocol: host.Protocol, App: "restore", Version: "v1", Models: []host.Model{{Ref: "chat", Source: "synthetic", Info: connection.ModelInfo{ID: "restore-model"}, Tools: true}}}, func(host.Envelope, func(string, any) error) error {
		t.Error("history restoration invoked the host")
		return nil
	})
	state := f.command(t, &v1.Command{Operation: &v1.Command_SelectSession{SelectSession: &v1.SelectSession{Create: true}}}).GetState()
	selected := f.command(t, &v1.Command{Operation: &v1.Command_SetModel{SetModel: &v1.ModelRequest{SessionId: state.Session.Id, External: &v1.HostReference{App: "restore", Ref: "chat", Version: "v1"}}}})
	if selected.GetError() != nil {
		t.Fatal(selected.GetError())
	}
	if err := f.app.CloseSession(f.ctx, state.Session.Id); err != nil {
		t.Fatal(err)
	}
	f.registry.Close()
	restored := f.command(t, &v1.Command{Operation: &v1.Command_SelectSession{SelectSession: &v1.SelectSession{SessionId: state.Session.Id}}})
	if restored.GetError() != nil || restored.GetState().GetModel().GetExternal().GetRef() != "chat" || restored.GetState().GetModel().ExternalStatus != "unavailable" {
		t.Fatal(restored)
	}
	if _, _, err := f.app.History(f.ctx, state.Session.Id, 0, 10); err != nil {
		t.Fatal(err)
	}
	start := f.command(t, &v1.Command{Operation: &v1.Command_Start{Start: &v1.StartRequest{SessionId: state.Session.Id, Key: "restore-unavailable", Text: "do not run without the host"}}})
	if start.GetTask() != nil || start.GetError().GetCode() != "unavailable" {
		t.Fatal(start)
	}
}
