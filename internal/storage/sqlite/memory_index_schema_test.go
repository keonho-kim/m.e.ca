// Purpose: Verify disposable-index format changes rebuild projections without changing canonical history.
// Pattern: Derived-index lifecycle regression tests.
// Usage: go test ./internal/storage/sqlite -run TestMemoryIndexFormat.
// Related: internal/storage/sqlite/memory_index_schema.go, internal/storage/sqlite/memory_index.go.
package sqlite

import (
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
)

func TestMemoryIndexFormatRebuildsUnversionedProjection(t *testing.T) {
	s := memoryContractStore(t)
	text := `{"data":"archived source decision"}`
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "tool", ToolCallID: "source", ToolName: "codemode", Content: text}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "archived source", 0, 10, nil); err != nil {
		t.Fatal(err)
	}
	index, err := s.openMemoryIndex(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := index.ExecContext(t.Context(), "PRAGMA user_version=0; DELETE FROM passage_terms; DELETE FROM passages;"); err != nil {
		t.Fatal(err)
	}
	if err := index.Close(); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "archived source", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 || page.Matches[0].Sequence != 1 {
		t.Fatalf("old watermark suppressed rebuilt source: %+v: %v", page, err)
	}
	passage, err := s.ReadMemory(t.Context(), s.session.ID, 1, 0, 512, nil)
	if err != nil || passage.Text != text {
		t.Fatalf("canonical original changed during rebuild: %+v: %v", passage, err)
	}
}

func TestMemoryIndexFormatRejectsUnknownVersionWithoutDeletingData(t *testing.T) {
	s := memoryContractStore(t)
	index, err := s.openMemoryIndex(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer index.Close()
	if _, err := index.ExecContext(t.Context(), "PRAGMA user_version=99; INSERT INTO state VALUES(1,42);"); err != nil {
		t.Fatal(err)
	}
	if other, err := s.openMemoryIndex(t.Context()); err == nil {
		_ = other.Close()
		t.Fatal("unsupported format was accepted")
	}
	var version, watermark int
	if err := index.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err := index.QueryRowContext(t.Context(), "SELECT through_sequence FROM state").Scan(&watermark); err != nil {
		t.Fatal(err)
	}
	if version != 99 || watermark != 42 {
		t.Fatalf("unknown stored format was mutated: version=%d watermark=%d", version, watermark)
	}
}

func TestMemoryIndexFormatRejectsNegativeWatermark(t *testing.T) {
	s := memoryContractStore(t)
	index, err := s.openMemoryIndex(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer index.Close()
	if _, err := index.ExecContext(t.Context(), "INSERT INTO state VALUES(1,-1)"); err != nil {
		t.Fatal(err)
	}
	if err := s.updateMemoryIndex(t.Context(), index, 0); err == nil {
		t.Fatal("corrupt watermark was accepted")
	}
}

func TestMemoryIndexFormatCandidatePageHonorsFrozenTimelineHead(t *testing.T) {
	s := memoryContractStore(t)
	for range 2 {
		if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: "저장 frozen source"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "frozen source", 0, 10, nil); err != nil {
		t.Fatal(err)
	}
	index, err := s.openMemoryIndex(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer index.Close()
	for _, query := range []string{"저장", "frozen source"} {
		hits, err := memoryCandidates(t.Context(), index, query, 0, 1)
		if err != nil || len(hits) != 1 || hits[0].sequence != 1 {
			t.Fatalf("concurrent index catch-up escaped timeline head: hits=%+v error=%v", hits, err)
		}
	}
}
