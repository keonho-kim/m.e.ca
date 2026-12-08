//go:build !tui

// Purpose: Run an authenticated host over real HTTP/SSE against the production server composition.
// Pattern: Integration fixture with joined network and storage lifetimes.
// Usage: Host contract tests use the production transport and durable engine path.
// Related: cmd/meca/server_host_test.go, cmd/meca/server_host_compaction_test.go.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/commands/server"
	"github.com/keonho-kim/meca/internal/commands/startup"
	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/config/bootstrap"
	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/serverapi"
	"github.com/keonho-kim/meca/internal/serverapi/detail"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
	"github.com/keonho-kim/meca/internal/tools/workspacegate"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const hostTestToken = "host-test-private-0123456789abcdefghijklmnopqrstuvwxyz"

type hostFixture struct {
	app          *server.Service
	registry     *host.Registry
	url, project string
	home         string
	ctx          context.Context
	client       *http.Client
	connection   v1.HostConnection
}
type hostHandler func(host.Envelope, func(string, any) error) error

func newHostFixture(t *testing.T, registration host.Registration, handler hostHandler) *hostFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	home, project := t.TempDir(), t.TempDir()
	cfg, err := bootstrap.Initialize(ctx, home)
	if err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(home, ".meca")
	sessions, err := sqlite.OpenSessions(filepath.Join(state, "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	vault := &credentials.Vault{State: state}
	_ = vault.Remember(hostTestToken)
	r := host.New()
	pages := detail.NewCache()
	d := projectDependencies{host: r, home: home, state: state, sessions: sessions, vault: vault, pages: pages, feed: server.NewFeed(), capacity: server.NewCapacity(2), effects: &workspacegate.Gate{}, attachments: server.NewAttachmentPool(), current: func() config.Config { return cfg }, update: func(ctx context.Context, apply func(*config.Config)) (config.Config, error) {
		next, err := config.Update(ctx, state, apply)
		if err == nil {
			cfg = next
		}
		return next, err
	}}
	runtime, err := d.open(ctx, startup.Mode{Project: project, Display: project}, "host-test")
	if err != nil {
		t.Fatal(err)
	}
	api := &serverapi.API{Host: r, ScopeID: "host-test", Service: runtime.Service, Redact: vault.Redact, Remember: vault.Remember, Details: pages, RedactRange: vault.RedactRange, RedactionVersion: vault.RedactionVersion, NewMask: vault.NewChunkMask, RedactPreview: vault.Redact}
	ready, network := make(chan string, 1), make(chan error, 1)
	go func() {
		network <- serverapi.ListenAndServe(ctx, api, hostTestToken, serverapi.Options{Protocol: "sse", Listen: "127.0.0.1:0"}, func(address string) { ready <- address })
	}()
	f := &hostFixture{registry: r, app: runtime.Service, project: project, home: home, ctx: ctx, client: &http.Client{}}
	select {
	case f.url = <-ready:
	case err := <-network:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	t.Cleanup(func() {
		cancel()
		if err := <-network; err != nil {
			t.Error(err)
		}
		if err := runtime.Close(); err != nil {
			t.Error(err)
		}
		r.Close()
		_ = pages.Close()
		f.client.CloseIdleConnections()
	})
	body, _ := json.Marshal(registration)
	f.post(t, "/v1/host", &v1.HostRegistration{RegistrationJson: body}, &f.connection)
	hostDone := make(chan error, 1)
	go func() { hostDone <- f.serveHost(handler) }()
	t.Cleanup(func() {
		cancel()
		if err := <-hostDone; err != nil && ctx.Err() == nil {
			t.Error(err)
		}
	})
	return f
}
func (f *hostFixture) post(t *testing.T, path string, input, output proto.Message) {
	t.Helper()
	body, _ := protojson.Marshal(input)
	req, _ := http.NewRequestWithContext(f.ctx, "POST", f.url+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+hostTestToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 && path != "/v1/command" {
		t.Fatalf("%s: %d %s", path, res.StatusCode, data)
	}
	if err := protojson.Unmarshal(data, output); err != nil {
		t.Fatal(err, string(data))
	}
}
func (f *hostFixture) command(t *testing.T, command *v1.Command) *v1.Reply {
	t.Helper()
	var reply v1.Reply
	f.post(t, "/v1/command", command, &reply)
	return &reply
}
func (f *hostFixture) serveHost(handler hostHandler) error {
	req, _ := http.NewRequestWithContext(f.ctx, "GET", f.url+"/v1/host/events?connection_id="+f.connection.Id, nil)
	req.Header.Set("Authorization", "Bearer "+hostTestToken)
	res, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	scan := bufio.NewScanner(res.Body)
	scan.Buffer(make([]byte, 4096), 2<<20)
	var payload []byte
	for scan.Scan() {
		line := scan.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var e v1.HostEvent
		if err := protojson.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &e); err != nil {
			return err
		}
		if e.Kind == "release" || e.Kind == "cancel" {
			continue
		}
		if e.Part == 0 {
			payload = nil
		}
		payload = append(payload, e.Payload...)
		if e.Part+1 < e.Parts {
			continue
		}
		envelope := host.Envelope{Call: e.CallId, Kind: e.Kind, Connection: e.ConnectionId, Payload: payload, Scope: host.Scope{Workspace: e.WorkspaceId, Session: e.SessionId, Task: e.TaskId, Agent: e.Agent}}
		seq := uint64(0)
		emit := func(kind string, value any) error {
			seq++
			body, err := json.Marshal(value)
			if err != nil {
				return err
			}
			encoded, _ := protojson.Marshal(&v1.HostResponse{ConnectionId: e.ConnectionId, CallId: e.CallId, Sequence: seq, Kind: kind, Payload: body})
			r, _ := http.NewRequestWithContext(f.ctx, "POST", f.url+"/v1/host/calls/"+e.CallId+"/events", bytes.NewReader(encoded))
			r.Header.Set("Authorization", "Bearer "+hostTestToken)
			r.Header.Set("Content-Type", "application/json")
			response, err := f.client.Do(r)
			if err != nil {
				return err
			}
			defer response.Body.Close()
			raw, _ := io.ReadAll(response.Body)
			if response.StatusCode != 200 {
				return io.ErrUnexpectedEOF
			}
			var ack v1.HostAcknowledgement
			return protojson.Unmarshal(raw, &ack)
		}
		if err := handler(envelope, emit); err != nil {
			return err
		}
	}
	return scan.Err()
}
