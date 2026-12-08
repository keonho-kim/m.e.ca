// Purpose: Persist visible timeline receipts with one bounded statement per commit page.
// Pattern: Transaction-local batch projection.
// Usage: Commit writes receipts after source rows and before the same atomic commit.
// Related: internal/storage/sqlite/commit.go, internal/storage/sqlite/visibility.go.
package sqlite

import (
	"context"
	"database/sql"
	"strings"
)

func writeVisibleRows(ctx context.Context, tx *sql.Tx, sequences []int64) error {
	for len(sequences) > 0 {
		count := min(len(sequences), 256)
		args := make([]any, count)
		for i, sequence := range sequences[:count] {
			args[i] = sequence
		}
		query := "INSERT INTO visible_timeline(sequence) VALUES " + strings.TrimSuffix(strings.Repeat("(?),", count), ",")
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
		sequences = sequences[count:]
	}
	return nil
}
