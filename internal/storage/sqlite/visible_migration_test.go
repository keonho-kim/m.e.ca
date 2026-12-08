// Purpose: Verify schema-29 visibility backfill preserves visible source ordering.
// Pattern: Repository migration integration test.
// Usage: go test ./internal/storage/sqlite -run TestVisibleTimelineMigration.
// Related: internal/storage/sqlite/migration_steps.go, internal/storage/sqlite/timeline.go.
package sqlite

import (
	"path/filepath"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func TestVisibleTimelineMigrationPreservesHistory(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	id, path, project := store.Session().ID, store.path, store.Session().ProjectRoot
	for _, message := range []model.Message{
		{Role: "user", Content: "visible request"},
		{Role: "system", Content: "private peer context"},
		{Role: "assistant", Content: ""},
	} {
		if err := store.AppendMessage(t.Context(), id, message); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.RecordEvent(t.Context(), id, record.Event{Kind: "tool_succeeded", Text: "visible result"}); err != nil {
		t.Fatal(err)
	}
	downgradeSessionTo28(t, store)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Dir(filepath.Dir(path))
	if _, err := MigrateSessions(t.Context(), directory); err != nil {
		t.Fatal(err)
	}
	catalog, err := OpenSessions(directory)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := catalog.Open(t.Context(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	page, _, err := reopened.TimelineSummaries(t.Context(), id, 0, 10, history.ReadBounds{})
	if err != nil {
		t.Fatal(err)
	}
	head, err := reopened.TimelineHead(t.Context(), id)
	if err != nil || len(page) != 2 || page[0].Message.Content != "visible request" || page[1].Event.Kind != "tool_succeeded" || head != page[1].Sequence {
		t.Fatalf("migrated visible history: head=%d page=%+v error=%v", head, page, err)
	}
}
