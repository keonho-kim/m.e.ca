// Purpose: Apply ordered session-schema changes inside one SQLite transaction.
// Pattern: Linear versioned migration registry.
// Usage: ApplySessionMigrations applies the step matching each saved database's user_version.
// Related: internal/storage/sqlite/migration_runner.go, internal/storage/sqlite/schema.go.
package sqlite

import (
	"context"
	"database/sql"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type migrationStep struct {
	from, to int
	apply    func(context.Context, *sql.Tx) error
}

const schemaRevisionTableV29 = `CREATE TABLE schema_revisions (
 revision TEXT PRIMARY KEY,
 checksum BLOB NOT NULL CHECK(length(checksum)=32)
) WITHOUT ROWID;`

const visibleTimelineTableV29 = `CREATE TABLE visible_timeline (
 sequence INTEGER PRIMARY KEY REFERENCES timeline(sequence)
) WITHOUT ROWID;`

const visibleMessageBackfillV29 = `INSERT INTO visible_timeline(sequence)
SELECT t.sequence FROM timeline t JOIN messages m ON t.kind='message' AND m.sequence=t.source_sequence
WHERE m.role IN ('user','assistant') AND
(m.content_bytes>0 OR json_array_length(m.body,'$.images')>0 OR json_type(m.body,'$.images')='null')`

const visibleEventBackfillV29 = `INSERT INTO visible_timeline(sequence)
SELECT t.sequence FROM timeline t JOIN tool_events e ON t.kind='event' AND e.sequence=t.source_sequence
WHERE e.kind IN (`

var sessionMigrations = []migrationStep{{from: 28, to: 29, apply: migrateSessionV29}}

func migrationAfter(version int) (migrationStep, error) {
	for _, step := range sessionMigrations {
		if step.from == version && step.to == version+1 {
			return step, nil
		}
	}
	return migrationStep{}, fault.New(diag.FailedPrecondition, diag.SqliteMigrationPathMissing, version, schemaVersion)
}

func migrateSessionV29(context.Context, *sql.Tx) error { return nil }

func migrateVisibleTimeline(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, visibleTimelineTableV29); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, visibleMessageBackfillV29)
	if err != nil {
		return err
	}
	args := make([]any, len(visibleEventKindsV29))
	for i, kind := range visibleEventKindsV29 {
		args[i] = kind
	}
	_, err = tx.ExecContext(ctx, visibleEventBackfillV29+placeholders(len(args))+`)`, args...)
	return err
}
