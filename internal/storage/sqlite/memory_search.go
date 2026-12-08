// Purpose: Search and read bounded passages from a saved conversation's experience.
// Pattern: Repository query adapter.
// Usage: Agent memory tools use source sequence references, never project files.
// Related: internal/storage/sqlite/memory_index.go, internal/agent/memory/types.go.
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
	"github.com/keonho-kim/meca/internal/storage/history"
)

func (s *Store) SearchMemory(ctx context.Context, session, query string, cursor int64, limit int, redactRange func(string, int, int) (string, error)) (page memory.Page, err error) {
	defer func() {
		if err != nil {
			page = memory.Page{}
		}
	}()
	if err := s.checkSession(session); err != nil {
		return page, err
	}
	query = strings.TrimSpace(query)
	if !utf8.ValidString(query) || query == "" || len(query) > 256 || cursor < 0 || limit < 1 || limit > 20 {
		return page, fault.New(diag.InvalidArgument, diag.MemorySearchInvalid)
	}
	// Team peer context may be hidden from the visible transcript while still
	// belonging to saved memory. Index through the committed raw timeline.
	var head int64
	if err := s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(sequence),0) FROM timeline").Scan(&head); err != nil {
		return page, err
	}
	index, err := s.openMemoryIndex(ctx)
	if err != nil {
		return page, err
	}
	defer func() { err = errors.Join(err, index.Close()) }()
	if err := s.updateMemoryIndex(ctx, index, head); err != nil {
		return page, err
	}
	hits, err := memoryCandidates(ctx, index, query, cursor, head)
	if err != nil {
		return page, err
	}
	for first := 0; first < len(hits); {
		if len(page.Matches) == limit {
			page.Cursor = hits[first].id + 1
			break
		}
		last := first + 1
		for last < len(hits) && hits[last].sequence == hits[first].sequence {
			last++
		}
		matches, err := s.sourceMemoryMatches(ctx, session, hits[first:last], query, limit-len(page.Matches), redactRange)
		if err != nil {
			return page, err
		}
		for i, candidate := range matches {
			if len(page.Matches) == limit {
				page.Cursor = hits[first+i].id + 1
				return page, nil
			}
			if candidate.found {
				page.Matches = append(page.Matches, candidate.match)
			}
		}
		first = last
	}
	if page.Cursor == 0 && len(hits) == 64 {
		page.Cursor = hits[len(hits)-1].id
	}
	page.Complete = page.Cursor == 0
	return page, nil
}

func (s *Store) ReadMemory(ctx context.Context, session string, sequence int64, offset, limit int, redactRange func(string, int, int) (string, error)) (memory.Passage, error) {
	if err := s.checkSession(session); err != nil {
		return memory.Passage{}, err
	}
	if sequence < 1 || offset < 0 || offset >= content.MaxBytes || limit < 1 || limit > 32<<10 {
		return memory.Passage{}, fault.New(diag.InvalidArgument, diag.MemoryPassageInvalid)
	}
	large, err := s.largeMemorySource(ctx, sequence)
	if err != nil {
		return memory.Passage{}, err
	}
	if large != nil {
		return large.readPassage(ctx, sequence, offset, limit, redactRange)
	}
	role, text, err := s.memorySource(ctx, session, sequence)
	if err != nil {
		return memory.Passage{}, err
	}
	if offset >= len(text) && offset != 0 {
		return memory.Passage{}, fault.New(diag.InvalidArgument, diag.MemoryPassageOffsetInvalid)
	}
	if offset < len(text) && !utf8.RuneStart(text[offset]) {
		return memory.Passage{}, fault.New(diag.InvalidArgument, diag.MemoryPassageOffsetInvalid)
	}
	end := min(len(text), offset+limit)
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end--
	}
	if end == offset && end < len(text) {
		return memory.Passage{}, fault.New(diag.InvalidArgument, diag.MemoryPassageLimitTooSmall)
	}
	selected := text[offset:end]
	if redactRange != nil {
		selected, err = redactRange(text, offset, end)
		if err != nil {
			return memory.Passage{}, err
		}
	}
	passage := memory.Passage{Sequence: sequence, Role: role, Text: strings.Clone(selected), Offset: offset}
	if end < len(text) {
		passage.Next = end
	}
	return passage, nil
}

func (s *Store) memorySource(ctx context.Context, session string, sequence int64) (string, string, error) {
	records, _, err := s.memoryRecords(ctx, session, sequence-1, sequence, history.Experience)
	if err != nil {
		return "", "", err
	}
	if len(records) != 1 || records[0].Sequence != sequence {
		return "", "", sql.ErrNoRows
	}
	return records[0].Role, strings.TrimSpace(records[0].Text), nil
}

// FTS and Go may fold a character to a different byte width. Return an offset
// in the original source so the excerpt and continuation remain aligned.
func memoryMatchOffset(source, query string) int {
	if offset := strings.Index(source, query); offset >= 0 {
		return offset
	}
	runes := utf8.RuneCountInString(query)
	for start := 0; start < len(source); {
		end := start
		count := 0
		for count < runes && end < len(source) {
			_, size := utf8.DecodeRuneInString(source[end:])
			end += size
			count++
		}
		if count == runes && strings.EqualFold(source[start:end], query) {
			return start
		}
		_, size := utf8.DecodeRuneInString(source[start:])
		start += size
	}
	return -1
}
