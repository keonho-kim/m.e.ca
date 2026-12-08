// Purpose: Build a disposable, disk-backed search index for one saved conversation.
// Pattern: Derived SQLite index adapter.
// Usage: SearchMemory catches the index up to a frozen timeline head before querying.
// Related: internal/storage/sqlite/memory_search.go, internal/storage/sqlite/memory_sources.go.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/compact"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func (s *Store) openMemoryIndex(ctx context.Context) (*sql.DB, error) {
	path := s.path + ".memory-index"
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return nil, fault.New(diag.FailedPrecondition, diag.MemoryIndexTargetInvalid)
		}
	} else if errors.Is(err, os.ErrNotExist) {
		file, createErr := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
		if createErr != nil && !errors.Is(createErr, os.ErrExist) {
			return nil, createErr
		}
		if file != nil {
			if err := file.Close(); err != nil {
				return nil, err
			}
		}
	} else {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fault.New(diag.StaleTarget, diag.MemoryIndexTargetInvalid)
	}
	endpoint := url.URL{Scheme: "file", Path: path}
	query := endpoint.Query()
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "cache_size(-2048)")
	query.Set("_txlock", "immediate")
	endpoint.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", endpoint.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := prepareMemoryIndex(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := os.Chmod(path, 0600); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func (s *Store) updateMemoryIndex(ctx context.Context, db *sql.DB, through int64) error {
	for {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		var indexed int64
		err = tx.QueryRowContext(ctx, "SELECT through_sequence FROM state WHERE singleton=1").Scan(&indexed)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return errors.Join(err, tx.Rollback())
		}
		if indexed < 0 {
			return errors.Join(fault.New(diag.IntegrityFailed, diag.MemoryIndexCursorInvalid), tx.Rollback())
		}
		if indexed >= through {
			return tx.Rollback()
		}
		largeSequence, err := s.nextLargeMemorySource(ctx, indexed, through)
		if err != nil {
			return errors.Join(err, tx.Rollback())
		}
		var next int64
		if largeSequence == indexed+1 {
			var source *largeMemorySource
			source, err = s.largeMemorySource(ctx, largeSequence)
			if err != nil {
				return errors.Join(err, tx.Rollback())
			}
			if source != nil {
				err = indexLargeMemorySource(ctx, tx, largeSequence, source)
				next = largeSequence
			}
		}
		if next == 0 {
			pageEnd := through
			if largeSequence > indexed+1 {
				pageEnd = largeSequence - 1
			}
			var records []compact.Record
			records, next, err = s.memoryRecords(ctx, s.session.ID, indexed, pageEnd, history.Experience)
			if err != nil {
				return errors.Join(err, tx.Rollback())
			}
			for _, record := range records {
				if err := indexMemoryRecord(ctx, tx, record); err != nil {
					return errors.Join(err, tx.Rollback())
				}
			}
		}
		if err != nil {
			return errors.Join(err, tx.Rollback())
		}
		if next <= indexed || next > through {
			return errors.Join(fault.New(diag.IntegrityFailed, diag.MemoryIndexCursorInvalid), tx.Rollback())
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO state(singleton,through_sequence) VALUES(1,?) ON CONFLICT(singleton) DO UPDATE SET through_sequence=excluded.through_sequence", next); err != nil {
			return errors.Join(err, tx.Rollback())
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
}

func indexMemoryRecord(ctx context.Context, tx *sql.Tx, record compact.Record) error {
	text := strings.TrimSpace(record.Text)
	for offset := 0; offset < len(text); {
		end := min(len(text), offset+16<<10)
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end--
		}
		if end <= offset {
			return fault.New(diag.IntegrityFailed, diag.MemoryPassageAdvanceInvalid)
		}
		if err := writeMemoryPassage(ctx, tx, record.Sequence, record.Role, offset, text[offset:end]); err != nil {
			return err
		}
		offset = end
		if end < len(text) {
			offset = end - 512
			for offset > 0 && !utf8.RuneStart(text[offset]) {
				offset--
			}
		}
	}
	return nil
}

func writeMemoryPassage(ctx context.Context, tx *sql.Tx, sequence int64, role string, offset int, text string) error {
	result, err := tx.ExecContext(ctx, "INSERT INTO passages(sequence,role,offset) VALUES(?,?,?)", sequence, role, offset)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO passage_terms(rowid,text) VALUES(?,?)", id, text)
	return err
}
