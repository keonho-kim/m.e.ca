// Purpose: Index one large verified source as overlapping bounded search passages.
// Pattern: Transaction-local streaming FTS projection.
// Usage: Memory-index catch-up writes provisional passages and commits after source verification.
// Related: internal/storage/sqlite/memory_index.go, internal/storage/sqlite/memory_stream_source.go.
package sqlite

import (
	"context"
	"database/sql"
	"unicode/utf8"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func indexLargeMemorySource(ctx context.Context, tx *sql.Tx, sequence int64, source *largeMemorySource) error {
	buffer := make([]byte, 0, (16<<10)+(32<<10))
	offset := 0
	length, err := source.stream(ctx, func(piece []byte) error {
		buffer = append(buffer, piece...)
		for len(buffer) > 16<<10 {
			end := 16 << 10
			for end > 0 && !utf8.RuneStart(buffer[end]) {
				end--
			}
			if end == 0 {
				return fault.New(diag.IntegrityFailed, diag.MemoryPassageAdvanceInvalid)
			}
			if err := writeMemoryPassage(ctx, tx, sequence, source.role, offset, string(buffer[:end])); err != nil {
				return err
			}
			next := end - 512
			for next > 0 && !utf8.RuneStart(buffer[next]) {
				next--
			}
			offset += next
			buffer = append(buffer[:0], buffer[next:]...)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Source trimming is known only after the complete stream is authenticated.
	// Remove provisional whitespace-only tails from both FTS and metadata.
	if _, err := tx.ExecContext(ctx, `DELETE FROM passage_terms WHERE rowid IN
(SELECT id FROM passages WHERE sequence=? AND offset>=?)`, sequence, length); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM passages WHERE sequence=? AND offset>=?", sequence, length); err != nil {
		return err
	}
	if length <= offset {
		return nil
	}
	if len(buffer) > length-offset {
		buffer = buffer[:length-offset]
	}
	return writeMemoryPassage(ctx, tx, sequence, source.role, offset, string(buffer))
}
