// Purpose: Atomically initialize or rebuild disposable memory indexes after projection changes.
// Pattern: Derived-cache schema boundary.
// Usage: openMemoryIndex checks the cache format before indexing canonical conversation sources.
// Related: internal/storage/sqlite/memory_index.go, internal/storage/sqlite/memory_stream_index.go.
package sqlite

import (
	"context"
	"database/sql"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const memoryIndexFormat = 1

const memoryIndexSchema = `CREATE TABLE state (singleton INTEGER PRIMARY KEY CHECK(singleton=1), through_sequence INTEGER NOT NULL);
CREATE TABLE passages (id INTEGER PRIMARY KEY, sequence INTEGER NOT NULL, role TEXT NOT NULL, offset INTEGER NOT NULL);
CREATE INDEX passage_sequence ON passages(sequence);
CREATE VIRTUAL TABLE passage_terms USING fts5(text, content='', contentless_delete=1, tokenize='trigram');
PRAGMA user_version=1;`

func prepareMemoryIndex(ctx context.Context, db *sql.DB) error {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == memoryIndexFormat {
		return nil
	}
	if version != 0 {
		return fault.New(diag.FailedPrecondition, diag.MemoryIndexFormatUnsupported, version)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Another reader may have completed the same derived-cache rebuild.
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == memoryIndexFormat {
		return nil
	}
	if version != 0 {
		return fault.New(diag.FailedPrecondition, diag.MemoryIndexFormatUnsupported, version)
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE IF EXISTS passage_terms; DROP TABLE IF EXISTS passages; DROP TABLE IF EXISTS state;"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, memoryIndexSchema); err != nil {
		return err
	}
	return tx.Commit()
}
