// Purpose: Keep authenticated host result delivery available until the engine's shutdown drain completes.
// Pattern: Synchronized listener lifecycle acceptance.
// Usage: go test -race ./internal/serverapi -run TestHostShutdownDrain.
// Related: internal/serverapi/network.go, internal/serverapi/host_http.go.
package serverapi

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/host"
	v1 "github.com/keonho-kim/meca/internal/serverapi/gen/mecav1"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestHostShutdownDrain(t *testing.T) {
	f := newFixture(t, nil, false)
	f.api.Host = host.New()
	defer f.api.Host.Close()
	connection, err := f.api.Host.Register(host.Registration{Protocol: host.Protocol, App: "shutdown", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	call, err := f.api.Host.Begin(t.Context(), connection.ID, "tool.execute", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer call.Release()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ready, draining, done := make(chan string, 1), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- ListenAndServe(ctx, f.api, testToken, Options{Protocol: "sse", Listen: "127.0.0.1:0", Drain: func() error {
			close(draining)
			cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			_, err := call.Next(cleanup)
			return err
		}}, func(address string) { ready <- address })
	}()
	waited := false
	defer func() {
		cancel()
		if !waited {
			<-done
		}
	}()
	address := <-ready
	cancel()
	<-draining
	body, _ := protojson.Marshal(&v1.HostResponse{ConnectionId: connection.ID, CallId: call.ID, Sequence: 1, Kind: "done", Payload: []byte(`{"partial":true}`)})
	request, _ := http.NewRequestWithContext(t.Context(), "POST", address+"/v1/host/calls/"+call.ID+"/events", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+testToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal("shutdown closed result delivery before drain", err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	if response.StatusCode != 200 {
		t.Fatal(response.StatusCode, string(data))
	}
	err = <-done
	waited = true
	if err != nil {
		t.Fatal(err)
	}
}
