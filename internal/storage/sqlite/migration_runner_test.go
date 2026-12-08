// Purpose: Verify explicit session migrations preserve originals and resume across public and team databases.
// Pattern: Temporary SQLite integration tests.
// Usage: go test ./internal/storage/sqlite -run TestSessionMigration.
// Related: internal/storage/sqlite/migration_runner.go, internal/storage/sqlite/migration_steps.go.
package sqlite

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/memory"
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func downgradeSessionTo28(t *testing.T, store *Store) {
	t.Helper()
	if _, err := store.db.ExecContext(t.Context(), "DROP TABLE visible_timeline; DROP TABLE schema_revisions; DROP TABLE context_releases; PRAGMA user_version=28"); err != nil {
		t.Fatal(err)
	}
}

func storedSchemaVersion(t *testing.T, path string) int {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	return version
}

func TestSessionMigrationBackfillsReleaseAndIsIdempotent(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	id, path, project := store.Session().ID, store.path, store.Session().ProjectRoot
	args := json.RawMessage(`{"message_ids":["completed-result"]}`)
	event := record.Event{Kind: "tool_succeeded", Text: "release_context completed", CallID: "release",
		Call:      &tool.Call{ID: "release", Name: memory.ReleaseTool, Arguments: args},
		Operation: &tool.Operation{Name: memory.ReleaseTool, Status: "tool_succeeded", CallID: "release"}}
	if err := store.RecordEvent(t.Context(), id, event); err != nil {
		t.Fatal(err)
	}
	downgradeSessionTo28(t, store)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Dir(filepath.Dir(path))
	result, err := MigrateSessions(t.Context(), directory)
	if err != nil || result.Inspected != 1 || result.Migrated != 1 || storedSchemaVersion(t, path) != schemaVersion {
		t.Fatalf("migration: %+v: %v", result, err)
	}
	catalog, err := OpenSessions(directory)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := catalog.Open(t.Context(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := reopened.ContextReleaseIDs(t.Context(), id, 0)
	if err != nil || len(ids) != 1 || ids[0] != "completed-result" {
		t.Fatalf("backfilled release: %v: %v", ids, err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	result, err = MigrateSessions(t.Context(), directory)
	if err != nil || result.Inspected != 1 || result.Migrated != 0 {
		t.Fatalf("repeated migration: %+v: %v", result, err)
	}
}

func TestSessionMigrationIncludesPrivateTeamDatabases(t *testing.T) {
	root, child := teamStorage(t)
	directory := filepath.Dir(filepath.Dir(root.path))
	paths := []string{root.path, child.path}
	downgradeSessionTo28(t, root)
	downgradeSessionTo28(t, child)
	if err := child.Close(); err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	result, err := MigrateSessions(t.Context(), directory)
	if err != nil || result.Inspected != 2 || result.Migrated != 2 {
		t.Fatalf("team migration: %+v: %v", result, err)
	}
	for _, path := range paths {
		if version := storedSchemaVersion(t, path); version != schemaVersion {
			t.Fatalf("team schema %s = %d", path, version)
		}
	}
}

func TestSessionMigrationRejectsUnknownVersionBeforeChangingOthers(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "sessions")
	catalog, err := OpenSessions(directory)
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	first, err := catalog.Create(t.Context(), project, project)
	if err != nil {
		t.Fatal(err)
	}
	second, err := catalog.Create(t.Context(), project, project)
	if err != nil {
		t.Fatal(err)
	}
	downgradeSessionTo28(t, first)
	if _, err := second.db.ExecContext(t.Context(), "PRAGMA user_version=30"); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateSessions(t.Context(), directory); err == nil {
		t.Fatal("unsupported version migrated")
	}
	if version := storedSchemaVersion(t, first.path); version != 28 {
		t.Fatalf("preflight changed prior session: %d", version)
	}
}

func TestSessionMigrationRollsBackMalformedRelease(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	path := store.path
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO tool_events(kind,body,raw_bytes,created_at) VALUES('tool_succeeded',?,1,'2026-01-01T00:00:00Z')`,
		[]byte(`{"kind":"tool_succeeded","operation":{"Name":"release_context"}}`)); err != nil {
		t.Fatal(err)
	}
	var eventSequence int64
	if err := store.db.QueryRowContext(t.Context(), "SELECT MAX(sequence) FROM tool_events").Scan(&eventSequence); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), "INSERT INTO timeline(kind,source_sequence) VALUES('event',?)", eventSequence); err != nil {
		t.Fatal(err)
	}
	downgradeSessionTo28(t, store)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateSessions(t.Context(), filepath.Dir(filepath.Dir(path))); err == nil {
		t.Fatal("malformed release was silently migrated")
	}
	if version := storedSchemaVersion(t, path); version != 28 {
		t.Fatalf("failed migration changed version: %d", version)
	}
}

func TestSessionMigrationExtendsExistingVersion29(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	id, path, project := store.Session().ID, store.path, store.Session().ProjectRoot
	for _, message := range []model.Message{{Role: "user", Content: "visible answer"}, {Role: "system", Content: "hidden peer context"}} {
		if err := store.AppendMessage(t.Context(), id, message); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.db.ExecContext(t.Context(), "DROP TABLE visible_timeline; DROP TABLE schema_revisions"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Dir(filepath.Dir(path))
	catalog, err := OpenSessions(directory)
	if err != nil {
		t.Fatal(err)
	}
	if opened, err := catalog.Open(t.Context(), project, id); err == nil {
		_ = opened.Close()
		t.Fatal("incomplete schema 29 was opened")
	}
	listed, err := catalog.Conversations(t.Context(), "")
	if err != nil || len(listed) != 1 || listed[0].Unavailable == "" {
		t.Fatalf("incomplete schema 29 was not listed for recovery: %+v: %v", listed, err)
	}
	result, err := MigrateSessions(t.Context(), directory)
	if err != nil || result.Inspected != 1 || result.Migrated != 1 || storedSchemaVersion(t, path) != 29 {
		t.Fatalf("same-version migration: %+v: %v", result, err)
	}
	reopened, err := catalog.Open(t.Context(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	head, err := reopened.TimelineHead(t.Context(), id)
	page, _, pageErr := reopened.TimelineSummaries(t.Context(), id, 0, 10, history.ReadBounds{})
	if err != nil || pageErr != nil || head != 1 || len(page) != 1 || page[0].Sequence != head {
		t.Fatalf("backfilled visibility: head=%d page=%+v errors=%v %v", head, page, err, pageErr)
	}
	result, err = MigrateSessions(t.Context(), directory)
	if err != nil || result.Migrated != 0 {
		t.Fatalf("repeated same-version migration: %+v: %v", result, err)
	}
}

func TestSessionMigrationRejectsChangedRevision(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	path := store.path
	if _, err := store.db.ExecContext(t.Context(), "UPDATE schema_revisions SET checksum=zeroblob(32)"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateSessions(t.Context(), filepath.Dir(filepath.Dir(path))); err == nil {
		t.Fatal("changed revision accepted")
	}
}
