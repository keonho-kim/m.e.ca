// Purpose: Search and read a large memory source with one verified stream per candidate group.
// Pattern: Streaming repository projection.
// Usage: SearchMemory and ReadMemory select this path before ordinary source hydration.
// Related: internal/storage/sqlite/memory_search.go, internal/storage/sqlite/memory_stream_range.go.
package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/memory"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/processmemory"
)

func (m *largeMemorySource) searchMatches(ctx context.Context, hits []memoryCandidate, query string, limit int, redactRange func(string, int, int) (string, error)) ([]memoryCandidateMatch, error) {
	starts := make([]int, len(hits))
	for i, hit := range hits {
		if hit.role != m.role {
			return nil, fault.New(diag.IntegrityFailed, diag.MemoryPassageSourceInvalid)
		}
		starts[i] = hit.offset
	}
	lease := processmemory.NewPayloadLease()
	defer lease.Close()
	// The excerpt may extend past the searched 16 KiB passage by up to 512 bytes.
	windows, err := m.textRanges(ctx, starts, (16<<10)+512, redactRange != nil, lease)
	if err != nil {
		return nil, err
	}
	matches := make([]memoryCandidateMatch, len(hits))
	foundCount := 0
	for i, window := range windows {
		start, end, found, err := memoryMatchRange(window.text, 0, query)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		selected := window.text[start:end]
		if redactRange != nil {
			selected, err = window.mask(ctx, start, end, redactRange)
			if err != nil {
				return nil, err
			}
		}
		matches[i] = memoryCandidateMatch{found: true, match: memory.Match{
			Sequence: hits[i].sequence, Offset: hits[i].offset + start, Role: m.role, Excerpt: strings.Clone(selected)}}
		foundCount++
		if foundCount == limit {
			break
		}
	}
	return matches, nil
}

func (m *largeMemorySource) readPassage(ctx context.Context, sequence int64, offset, limit int, redactRange func(string, int, int) (string, error)) (memory.Passage, error) {
	lease := processmemory.NewPayloadLease()
	defer lease.Close()
	windows, err := m.textRanges(ctx, []int{offset}, limit, redactRange != nil, lease)
	if err != nil {
		return memory.Passage{}, err
	}
	window := windows[0]
	if window.length == 0 {
		return memory.Passage{}, sql.ErrNoRows
	}
	if offset >= window.length && offset != 0 || len(window.text) > 0 && !utf8.RuneStart(window.text[0]) {
		return memory.Passage{}, fault.New(diag.InvalidArgument, diag.MemoryPassageOffsetInvalid)
	}
	end := min(window.length-offset, limit)
	end = alignedMemoryEnd(window.text, end)
	if end == 0 && offset < window.length {
		return memory.Passage{}, fault.New(diag.InvalidArgument, diag.MemoryPassageLimitTooSmall)
	}
	selected := window.text[:end]
	if redactRange != nil {
		selected, err = window.mask(ctx, 0, end, redactRange)
		if err != nil {
			return memory.Passage{}, err
		}
	}
	passage := memory.Passage{Sequence: sequence, Role: m.role, Text: strings.Clone(selected), Offset: offset}
	if offset+end < window.length {
		passage.Next = offset + end
	}
	return passage, nil
}
