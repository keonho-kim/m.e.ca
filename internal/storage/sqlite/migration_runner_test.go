// Purpose: Verify explicit session migrations preserve originals and resume across public and team databases.
// Pattern: Temporary SQLite integration tests.
// Usage: go test ./internal/storage/sqlite -run TestSessionMigration.
// Related: internal/storage/sqlite/migration_runner.go, internal/storage/sqlite/migration_steps.go.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func downgradeSessionTo28(t *testing.T, store *Store) {
	t.Helper()
	if _, err := store.db.ExecContext(t.Context(), "DROP TABLE IF EXISTS swarm_jobs; DROP TABLE IF EXISTS session_options; DROP TABLE payload_blocks; DROP TABLE visible_timeline; DROP TABLE schema_revisions; PRAGMA user_version=28"); err != nil {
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

func TestSessionMigrationRetiresReleaseProjectionAndPreservesOriginals(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	id, path, project := store.Session().ID, store.path, store.Session().ProjectRoot
	if err := store.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "preserved original"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), "CREATE TABLE context_releases(timeline_sequence INTEGER,message_id TEXT); DELETE FROM schema_revisions WHERE revision='29.unattended_execution'"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Dir(filepath.Dir(path))
	result, err := migrateSessions(t.Context(), directory)
	if err != nil || result.Migrated != 1 {
		t.Fatal(result, err)
	}
	catalog, err := OpenSessions(directory)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := catalog.Open(t.Context(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	var tables int
	if err := reopened.db.QueryRowContext(t.Context(), "SELECT count(*) FROM sqlite_master WHERE name='context_releases'").Scan(&tables); err != nil || tables != 0 {
		t.Fatal("retired projection remains", tables, err)
	}
	messages, err := reopened.ContextMessages(t.Context(), id, 0, 1<<20, false, nil)
	if err != nil || len(messages) != 1 || messages[0].Content != "preserved original" {
		t.Fatal(messages, err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	result, err = migrateSessions(t.Context(), directory)
	if err != nil || result.Migrated != 0 {
		t.Fatal("migration replayed", result, err)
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
	result, err := migrateSessions(t.Context(), directory)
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
	if _, err := migrateSessions(t.Context(), directory); err == nil {
		t.Fatal("unsupported version migrated")
	}
	if version := storedSchemaVersion(t, first.path); version != 28 {
		t.Fatalf("preflight changed prior session: %d", version)
	}
}

func TestSessionMigrationRollsBackCorruptOriginal(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	path := store.path
	if err := store.AppendMessage(t.Context(), store.Session().ID, model.Message{Role: "user", Content: strings.Repeat("x", 2<<20)}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), "DELETE FROM payload_blocks; UPDATE payloads SET codec=0,body=zeroblob(raw_bytes)"); err != nil {
		t.Fatal(err)
	}
	downgradeSessionTo28(t, store)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := migrateSessions(t.Context(), filepath.Dir(filepath.Dir(path))); err == nil {
		t.Fatal("corrupt original was migrated")
	}
	if version := storedSchemaVersion(t, path); version != 28 {
		t.Fatal("failed migration changed schema", version)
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
	if _, err := store.db.ExecContext(t.Context(), "DROP TABLE IF EXISTS swarm_jobs; DROP TABLE IF EXISTS session_options; DROP TABLE payload_blocks; DROP TABLE visible_timeline; DROP TABLE schema_revisions"); err != nil {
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
	result, err := migrateSessions(t.Context(), directory)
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
	result, err = migrateSessions(t.Context(), directory)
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
	if _, err := migrateSessions(t.Context(), filepath.Dir(filepath.Dir(path))); err == nil {
		t.Fatal("changed revision accepted")
	}
}

func TestSessionMigrationCancelRollsBackOpenDatabase(t *testing.T) {
	store, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	downgradeSessionTo28(t, store)
	path := store.path
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	previous := sessionMigrations[0].apply
	defer func() { sessionMigrations[0].apply = previous }()
	sessionMigrations[0].apply = func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE sessions SET summary='cancelled'"); err != nil {
			return err
		}
		cancel()
		return ctx.Err()
	}
	result, err := migrateSessions(ctx, filepath.Dir(filepath.Dir(path)))
	if !errors.Is(err, context.Canceled) || result.Migrated != 0 || storedSchemaVersion(t, path) != 28 {
		t.Fatal(result, err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE summary='cancelled'").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func migrateSessions(ctx context.Context, directory string) (summary MigrationSummary, err error) {
	summary, err = InspectSessions(ctx, directory)
	if err != nil {
		return summary, err
	}
	return ApplySessionMigrations(ctx, directory, summary)
}
