// Purpose: Read and validate a bounded metadata page before hydrating canonical memory sources.
// Pattern: SQLite search projection.
// Usage: SearchMemory closes derived-index rows before grouping hits by immutable source.
// Related: internal/storage/sqlite/memory_search.go, internal/storage/sqlite/memory_stream_search.go.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/memory"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/storage/content"
)

type memoryCandidate struct {
	id, sequence int64
	role         string
	offset       int
}

type memoryCandidateMatch struct {
	match memory.Match
	found bool
}

func memoryCandidates(ctx context.Context, index *sql.DB, query string, cursor, through int64) (hits []memoryCandidate, err error) {
	if cursor == 0 {
		cursor = 1 << 62
	}
	var rows *sql.Rows
	if utf8.RuneCountInString(query) < 3 {
		rows, err = index.QueryContext(ctx, `SELECT id,sequence,role,offset FROM passages WHERE id<? AND sequence<=? ORDER BY id DESC LIMIT 64`, cursor, through)
	} else {
		phrase := `"` + strings.ReplaceAll(query, `"`, `""`) + `"`
		rows, err = index.QueryContext(ctx, `SELECT p.id,p.sequence,p.role,p.offset FROM passage_terms f JOIN passages p ON p.id=f.rowid WHERE passage_terms MATCH ? AND p.id<? AND p.sequence<=? ORDER BY p.id DESC LIMIT 64`, phrase, cursor, through)
	}
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var hit memoryCandidate
		if err := rows.Scan(&hit.id, &hit.sequence, &hit.role, &hit.offset); err != nil {
			return nil, err
		}
		if hit.id < 1 || hit.sequence < 1 || hit.offset < 0 || hit.offset >= content.MaxBytes {
			return nil, fault.New(diag.IntegrityFailed, diag.MemoryPassageSourceInvalid)
		}
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}

func (s *Store) sourceMemoryMatches(ctx context.Context, session string, hits []memoryCandidate, query string, limit int, redactRange func(string, int, int) (string, error)) ([]memoryCandidateMatch, error) {
	large, err := s.largeMemorySource(ctx, hits[0].sequence)
	if err != nil {
		return nil, err
	}
	if large != nil {
		return large.searchMatches(ctx, hits, query, limit, redactRange)
	}
	role, source, err := s.memorySource(ctx, session, hits[0].sequence)
	if err != nil {
		return nil, err
	}
	matches := make([]memoryCandidateMatch, len(hits))
	foundCount := 0
	for i, hit := range hits {
		if role != hit.role {
			return nil, fault.New(diag.IntegrityFailed, diag.MemoryPassageSourceInvalid)
		}
		start, end, found, err := memoryMatchRange(source, hit.offset, query)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		selected := source[start:end]
		if redactRange != nil {
			selected, err = redactRange(source, start, end)
			if err != nil {
				return nil, err
			}
		}
		matches[i] = memoryCandidateMatch{found: true, match: memory.Match{
			Sequence: hit.sequence, Offset: start, Role: role, Excerpt: strings.Clone(selected)}}
		foundCount++
		if foundCount == limit {
			break
		}
	}
	return matches, nil
}

func memoryMatchRange(source string, offset int, query string) (int, int, bool, error) {
	if offset < 0 || offset >= len(source) || !utf8.RuneStart(source[offset]) {
		return 0, 0, false, fault.New(diag.IntegrityFailed, diag.MemoryPassageSourceInvalid)
	}
	end := alignedMemoryEnd(source, min(len(source), offset+16<<10))
	at := memoryMatchOffset(source[offset:end], query)
	if at < 0 {
		return 0, 0, false, nil
	}
	start := offset + max(0, at-80)
	for start > offset && !utf8.RuneStart(source[start]) {
		start--
	}
	end = alignedMemoryEnd(source, min(len(source), start+512))
	return start, end, true, nil
}
