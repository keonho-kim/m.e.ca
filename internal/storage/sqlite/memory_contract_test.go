// Purpose: Verify memory retrieval keeps source semantics, valid offsets and bounded admission.
// Pattern: Repository contract regression tests.
// Usage: go test ./internal/storage/sqlite -run TestMemoryContract.
// Related: internal/storage/sqlite/memory_search.go, internal/storage/sqlite/memory_sources.go.
package sqlite

import (
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/processmemory"
)

func memoryContractStore(t *testing.T) *Store {
	t.Helper()
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestMemoryContractToolOriginalDoesNotDependOnSize(t *testing.T) {
	for _, size := range []int{64 << 10, (1 << 20) + 20} {
		s := memoryContractStore(t)
		text := `{"data":"` + strings.Repeat("x", size) + ` archived source decision"}`
		if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "tool", ToolCallID: "source", ToolName: "codemode", Content: text}); err != nil {
			t.Fatal(err)
		}
		page, err := s.SearchMemory(t.Context(), s.session.ID, "archived source decision", 0, 10, nil)
		if err != nil || len(page.Matches) != 1 {
			t.Fatalf("%d-byte original: %+v: %v", len(text), page, err)
		}
		passage, err := s.ReadMemory(t.Context(), s.session.ID, 1, 0, 32, nil)
		if err != nil || passage.Text != text[:32] {
			t.Fatalf("original coordinates changed with size: %+v: %v", passage, err)
		}
	}
}

func TestMemoryContractTrailingWhitespaceDoesNotCreateInvalidPassages(t *testing.T) {
	s := memoryContractStore(t)
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: "저장" + strings.Repeat(" ", (1<<20)+100)}); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "저장", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 || !page.Complete {
		t.Fatalf("trimmed source: %+v: %v", page, err)
	}
	if page.Matches[0].Offset != 0 || page.Matches[0].Excerpt != "저장" {
		t.Fatalf("invalid trimmed-source coordinates: %+v", page.Matches[0])
	}
}

func TestMemoryContractRejectsCorruptIndexOffset(t *testing.T) {
	s := memoryContractStore(t)
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: "known source example"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "known source", 0, 10, nil); err != nil {
		t.Fatal(err)
	}
	index, err := s.openMemoryIndex(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := index.ExecContext(t.Context(), "UPDATE passages SET offset=-1"); err != nil {
		t.Fatal(err)
	}
	if err := index.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "known source", 0, 10, nil); err == nil {
		t.Fatal("corrupt derived offset was accepted")
	}
}

func TestMemoryContractDoesNotReserveAnExcludedNextRecord(t *testing.T) {
	s := memoryContractStore(t)
	for _, text := range []string{"small visible", strings.Repeat("x", 17<<20)} {
		if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: text}); err != nil {
			t.Fatal(err)
		}
	}
	lease := processmemory.NewPayloadLease()
	defer lease.Close()
	if err := lease.Resize(int(processmemory.PayloadBytes) - (32 << 20)); err != nil {
		t.Fatal(err)
	}
	page, cursor, err := s.MemoryRecords(t.Context(), s.session.ID, 0, 2)
	if err != nil || len(page) != 1 || cursor != 1 || page[0].Text != "small visible" {
		t.Fatalf("excluded original consumed page admission: page=%+v cursor=%d error=%v", page, cursor, err)
	}
}

func TestMemoryContractReadRejectsLimitsThatCannotFitTheNextRune(t *testing.T) {
	for _, suffix := range []string{"모리", strings.Repeat("x", (1<<20)+1)} {
		s := memoryContractStore(t)
		if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: "메" + suffix}); err != nil {
			t.Fatal(err)
		}
		for _, limit := range []int{1, 2} {
			if _, err := s.ReadMemory(t.Context(), s.session.ID, 1, 0, limit, nil); err == nil {
				t.Fatalf("%d-byte read returned success without advancing past the next UTF-8 character", limit)
			}
		}
		passage, err := s.ReadMemory(t.Context(), s.session.ID, 1, 0, 3, nil)
		if err != nil || passage.Text != "메" || passage.Next != 3 {
			t.Fatalf("a complete UTF-8 character did not advance: %+v: %v", passage, err)
		}
	}
}

func TestMemoryContractEmptySourceEligibilityDoesNotDependOnSize(t *testing.T) {
	for _, size := range []int{16, (1 << 20) + 1} {
		s := memoryContractStore(t)
		if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: strings.Repeat(" ", size)}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ReadMemory(t.Context(), s.session.ID, 1, 0, 32, nil); err == nil {
			t.Fatalf("%d-byte blank source was accepted as searchable evidence", size)
		}
	}
}
