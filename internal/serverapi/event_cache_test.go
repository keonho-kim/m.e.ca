// Purpose: Verify projection reuse, invalidation and concurrent reads.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/serverapi.
// Related: internal/serverapi/event_cache.go.
package serverapi

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/commands/server"
	"github.com/keonho-kim/meca/internal/config/credentials"
)

func TestEventProjectionCacheRevisionAndRelease(t *testing.T) {
	vault := &credentials.Vault{}
	var calls atomic.Int32
	api := &API{Redact: func(value string) string { calls.Add(1); return vault.Redact(value) }, RedactionVersion: vault.RedactionVersion}
	first, second := api.events.observe(), api.events.observe()
	defer second()
	event := server.Event{Cursor: "epoch:1", Record: record.Event{Kind: "progress", Text: "later-secret"}}
	notification := api.projectEvent(event)
	encoded, err := api.notificationJSON(notification)
	if err != nil {
		t.Fatal(err)
	}
	before := calls.Load()
	reused, err := api.notificationJSON(api.projectEvent(event))
	if err != nil || !bytes.Equal(encoded, reused) || calls.Load() != before {
		t.Fatal("identical observers repeated projection", err)
	}
	if err := vault.Remember("later-secret"); err != nil {
		t.Fatal(err)
	}
	masked, err := api.notificationJSON(api.projectEvent(event))
	if err != nil || bytes.Contains(masked, []byte("later-secret")) {
		t.Fatal("old cache crossed credential revision", err)
	}
	if event.Record.Text != "later-secret" {
		t.Fatal("cache changed the shared replay record")
	}
	// Another observer has already advanced the registry. A detached old
	// notification must still be re-masked rather than trusting that registry.
	masked, err = api.notificationJSON(notification)
	if err != nil || bytes.Contains(masked, []byte("later-secret")) {
		t.Fatal("detached projection crossed credential revision", err)
	}
	first()
	if api.events.bytes != 0 || len(api.events.values) != 0 {
		t.Fatal("last shared observer retained event encodings")
	}
}

func TestEventProjectionIndependent(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	api := &API{RedactionVersion: func() int { return 0 }, Redact: func(value string) string {
		if value == "blocked" {
			once.Do(func() { close(started); <-release })
		}
		return value
	}}
	defer api.events.observe()()
	defer api.events.observe()()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		api.projectEvent(server.Event{Cursor: "epoch:1", Record: record.Event{Kind: "progress", Text: "blocked"}})
	}()
	<-started
	other := make(chan struct{})
	go func() {
		defer close(other)
		api.projectEvent(server.Event{Cursor: "epoch:2", Record: record.Event{Kind: "progress", Text: "independent"}})
	}()
	select {
	case <-other:
	case <-time.After(time.Second):
		close(release)
		<-finished
		<-other
		t.Fatal("unrelated event held behind the global projection lock")
	}
	close(release)
	<-finished
}
