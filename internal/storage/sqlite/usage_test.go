// Purpose: Verify token usage storage, cache ownership and cancellation.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/storage/sqlite.
// Related: internal/storage/sqlite/usage.go, internal/storage/sqlite/events.go, internal/storage/sqlite/catalog.go.
package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestTokenUsagePersistsAndRejectsInvalidCounts(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx := context.Background()
	session := store.Session()
	for _, usage := range []modelapi.TokenUsage{{Input: 12, Output: 3}, {Input: 8, Output: 5}} {
		if err := store.RecordEvent(ctx, session.ID, runrecord.Event{Kind: "usage", Usage: &usage}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.RecordEvent(ctx, session.ID, runrecord.Event{Kind: "usage", Usage: &modelapi.TokenUsage{Input: -1}}); err == nil {
		t.Fatal("negative token count persisted")
	}
	total, err := store.TokenUsage(ctx, session.ID)
	if err != nil || total.Input != 20 || total.Output != 8 {
		t.Fatalf("total=%+v err=%v", total, err)
	}
	unsupported := `{"kind":"usage","usage":{"input":100,"output":50,"estimated":true}}`
	if _, err := store.db.ExecContext(ctx, "INSERT INTO tool_events(kind,body,raw_bytes,created_at) VALUES('usage',?,?,?)", unsupported, len(unsupported), "2026-10-13T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.TokenUsage(ctx, session.ID); err == nil {
		t.Fatal("estimated record accepted as actual usage")
	}
	var retained string
	if err := store.db.QueryRowContext(ctx, "SELECT body FROM tool_events ORDER BY sequence DESC LIMIT 1").Scan(&retained); err != nil || retained != unsupported {
		t.Fatalf("unsupported record modified: %q %v", retained, err)
	}
}

func TestReferenceHandlesDoNotPopulateTokenUsageCache(t *testing.T) {
	ctx, project := t.Context(), t.TempDir()
	sessions, err := OpenSessions(filepath.Join(t.TempDir(), "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := sessions.Create(ctx, project, project)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := sessions.Create(ctx, project, project)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	references := ProjectReferences{Sessions: sessions, Project: project}
	for _, store := range []*Store{first, second} {
		if _, err := references.List(ctx, store.Session().ID); err != nil {
			t.Fatal(err)
		}
	}
	if len(sessions.usage.entries) != 0 {
		t.Fatal("reference-only handles allocated unused token aggregates")
	}
	if _, err := first.TokenUsage(ctx, first.Session().ID); err != nil {
		t.Fatal(err)
	}
	cached := first.usage
	if cached == nil || len(sessions.usage.entries) != 1 {
		t.Fatal("usage query did not bind its shared projection")
	}
	if err := references.Rewrite(ctx, func(_ context.Context, path string) (string, error) { return path, nil }, func(string, []string) {}); err != nil {
		t.Fatal(err)
	}
	if len(sessions.usage.entries) != 1 || sessions.usage.entries[first.path] != cached {
		t.Fatal("reference scan polluted the verified token cache")
	}
}

func TestUsageAdmissionCancellation(t *testing.T) {
	var projection usageProjection
	release, err := projection.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { _, err := projection.acquire(ctx); done <- err }()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal("reader ignored cancellation while another query owns the projection", err)
	}
	release()
	release, err = projection.acquire(t.Context())
	if err != nil {
		t.Fatal("canceled admission retained its permit", err)
	}
	release()
}
