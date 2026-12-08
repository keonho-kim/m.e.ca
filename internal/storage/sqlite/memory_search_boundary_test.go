// Purpose: Verify large-source batching preserves passage boundaries, paging, masking and budget release.
// Pattern: Saved-memory contract regression tests.
// Usage: go test ./internal/storage/sqlite -run TestMemoryBoundary.
// Related: internal/storage/sqlite/memory_stream_search.go, internal/storage/sqlite/memory_stream_range.go.
package sqlite

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/redaction"
)

func TestMemoryBoundaryExcerptExtendsPastSearchWindow(t *testing.T) {
	s := memoryContractStore(t)
	phrase := "끝부분의 결정"
	text := strings.Repeat("x", (16<<10)-len(phrase)-1) + phrase + strings.Repeat("뒤", 400000)
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: text}); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, phrase, 0, 10, nil)
	if err != nil || len(page.Matches) != 2 || !page.Complete {
		t.Fatalf("overlapping search-window end: matches=%d complete=%t error=%v", len(page.Matches), page.Complete, err)
	}
	for _, match := range page.Matches {
		if !utf8.ValidString(match.Excerpt) || !strings.Contains(match.Excerpt, phrase) || match.Excerpt != text[match.Offset:match.Offset+len(match.Excerpt)] {
			t.Fatalf("excerpt did not preserve original UTF-8 coordinates: %+v", match)
		}
	}
}

func TestMemoryBoundaryLargeSourcePagingAndMasking(t *testing.T) {
	s := memoryContractStore(t)
	const phrase = "archived marker"
	const secret = "credential-canary"
	unit := strings.Repeat("x", 1600) + " " + secret + " " + phrase + strings.Repeat("y", 31000) + "\n"
	text := strings.Repeat(unit, 80)
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: text}); err != nil {
		t.Fatal(err)
	}
	var registry redaction.Registry
	if err := registry.Remember(secret); err != nil {
		t.Fatal(err)
	}
	seen := make(map[int]bool)
	var cursor int64
	previousOffset := len(text)
	for pages := 0; ; pages++ {
		if pages > 20 {
			t.Fatal("search cursor did not terminate")
		}
		page, err := s.SearchMemory(t.Context(), s.session.ID, phrase, cursor, 7, registry.RedactRange)
		if err != nil || len(page.Matches) > 7 {
			t.Fatalf("page %d: matches=%d error=%v", pages, len(page.Matches), err)
		}
		for _, match := range page.Matches {
			if match.Sequence != 1 || match.Role != "user" || match.Offset > previousOffset {
				t.Fatalf("source identity or descending order changed: %+v", match)
			}
			end := min(len(text), match.Offset+512)
			want, err := registry.RedactRange(text, match.Offset, end)
			if err != nil || match.Excerpt != want || !strings.Contains(match.Excerpt, phrase) || strings.Contains(match.Excerpt, secret) {
				t.Fatalf("batched masking differs from original-source masking at %d: %v", match.Offset, err)
			}
			at := strings.Index(text[match.Offset:end], phrase)
			seen[match.Offset+at] = true
			previousOffset = match.Offset
		}
		if page.Complete {
			if page.Cursor != 0 || len(seen) != 80 {
				t.Fatalf("incomplete source coverage: cursor=%d unique-markers=%d", page.Cursor, len(seen))
			}
			break
		}
		if page.Cursor <= 0 || cursor != 0 && page.Cursor >= cursor {
			t.Fatalf("cursor did not advance: previous=%d next=%d", cursor, page.Cursor)
		}
		cursor = page.Cursor
	}
}

func TestMemoryBoundaryReturnsReservationsAfterFailure(t *testing.T) {
	s := memoryContractStore(t)
	text := strings.Repeat(strings.Repeat("x", 20000)+" archived decision ", 80)
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: text}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "archived decision", 0, 20, nil); err != nil {
		t.Fatal(err)
	}
	blocked := processmemory.NewPayloadLease()
	defer blocked.Close()
	if err := blocked.Resize(int(processmemory.PayloadBytes) - (128 << 10)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "archived decision", 0, 20, nil); err == nil {
		t.Fatal("range allocation bypassed payload admission")
	}
	blocked.Close()
	maskFailure := errors.New("mask canceled by caller")
	mask := func(string, int, int) (string, error) { return "", maskFailure }
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "archived decision", 0, 20, mask); !errors.Is(err, maskFailure) {
		t.Fatalf("masking failure was lost: %v", err)
	}
	if _, err := s.ReadMemory(t.Context(), s.session.ID, 1, 0, 512, mask); !errors.Is(err, maskFailure) {
		t.Fatalf("read masking failure was lost: %v", err)
	}
	all := processmemory.NewPayloadLease()
	defer all.Close()
	if err := all.Resize(int(processmemory.PayloadBytes)); err != nil {
		t.Fatalf("failed reads retained reservations: %v", err)
	}
}

func TestMemoryBoundaryDiscardsEarlierMatchesWhenLaterSourceIsCorrupt(t *testing.T) {
	s := memoryContractStore(t)
	for _, text := range []string{strings.Repeat("x", (1<<20)+1) + " archived decision", "newer archived decision"} {
		if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: text}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "archived decision", 0, 10, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(t.Context(), "UPDATE payloads SET digest=zeroblob(32) WHERE raw_bytes>=?", largeMemoryTextBytes); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "archived decision", 0, 10, nil)
	if err == nil || len(page.Matches) != 0 || page.Cursor != 0 || page.Complete {
		t.Fatalf("provisional matches escaped failed verification: matches=%d cursor=%d complete=%t error=%v", len(page.Matches), page.Cursor, page.Complete, err)
	}
}
