// Purpose: Apply ordered session-schema changes inside one SQLite transaction.
// Pattern: Linear versioned migration registry.
// Usage: MigrateSessions applies the step matching each saved database's user_version.
// Related: internal/storage/sqlite/migration_runner.go, internal/storage/sqlite/schema.go.
package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type migrationStep struct {
	from, to int
	apply    func(context.Context, *sql.Tx) error
}

// This SQL is the immutable 28-to-29 step. Later schema edits add new steps.
const contextReleaseTableV29 = `CREATE TABLE context_releases (
 timeline_sequence INTEGER NOT NULL REFERENCES timeline(sequence),
 message_id TEXT NOT NULL CHECK(length(CAST(message_id AS BLOB)) BETWEEN 1 AND 128),
 PRIMARY KEY(timeline_sequence,message_id)
) WITHOUT ROWID;`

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

var sessionMigrations = []migrationStep{{from: 28, to: 29, apply: migrateReleases}}

func migrationAfter(version int) (migrationStep, error) {
	for _, step := range sessionMigrations {
		if step.from == version && step.to == version+1 {
			return step, nil
		}
	}
	return migrationStep{}, fault.New(diag.FailedPrecondition, diag.SqliteMigrationPathMissing, version, schemaVersion)
}

func migrateReleases(ctx context.Context, tx *sql.Tx) (err error) {
	if _, err := tx.ExecContext(ctx, contextReleaseTableV29); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT t.sequence,e.body FROM timeline t JOIN tool_events e
ON t.kind='event' AND t.source_sequence=e.sequence
WHERE e.kind='tool_succeeded' AND json_extract(e.body,'$.operation.Name')='release_context'
ORDER BY t.sequence`)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var sequence int64
		var body []byte
		if err := rows.Scan(&sequence, &body); err != nil {
			return err
		}
		var event runrecord.Event
		if err := json.Unmarshal(body, &event); err != nil {
			return err
		}
		ids, err := releaseMessageIDs(&event)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return fault.New(diag.IntegrityFailed, diag.ContextReleaseInvalid)
		}
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx, "INSERT INTO context_releases(timeline_sequence,message_id) VALUES(?,?)", sequence, id); err != nil {
				return err
			}
		}
	}
	return rows.Err()
}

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
