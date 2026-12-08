// Purpose: Verify large saved-memory sources remain searchable, bounded and authenticated.
// Pattern: Repository behavior tests.
// Usage: go test ./internal/storage/sqlite -run TestLargeMemory.
// Related: internal/storage/sqlite/memory_stream_source.go, internal/storage/sqlite/memory_index.go.
package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/redaction"
)

func TestLargeMemorySourceSearchesAndReadsAcrossPassages(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	content := strings.Repeat("x", (2<<20)+(16<<10)-8) + "경계에 걸친 메모리 결정"
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: content}); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "경계에 걸친 메모리 결정", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 {
		t.Fatalf("large search: %+v: %v", page, err)
	}
	passage, err := s.ReadMemory(t.Context(), s.session.ID, page.Matches[0].Sequence, page.Matches[0].Offset, 512, nil)
	if err != nil || !strings.Contains(passage.Text, "경계에 걸친 메모리 결정") {
		t.Fatalf("large read: %+v: %v", passage, err)
	}
	if _, err := s.ReadMemory(t.Context(), s.session.ID, 1, len(content)-1, 32, nil); err == nil {
		t.Fatal("offset inside the final UTF-8 rune was accepted")
	}
}

func TestLargeMemoryToolResultSearchesSavedOriginal(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	content := `{"data":"` + strings.Repeat("x", 2<<20) + ` unique tool memory decision"}`
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "tool", ToolCallID: "large", ToolName: "codemode", Content: content}); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "unique tool memory decision", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 || page.Matches[0].Role != "observation" {
		t.Fatalf("tool original search: %+v: %v", page, err)
	}
	read, err := s.ReadMemory(t.Context(), s.session.ID, 1, page.Matches[0].Offset, 128, nil)
	if err != nil || !strings.Contains(read.Text, "unique tool memory decision") {
		t.Fatalf("tool original read: %+v: %v", read, err)
	}
}

func TestLargeMemoryComposedToolResultVerifiesReferencedLeaves(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	shared := `{"nested":"` + strings.Repeat("x", 2<<20) + `"}`
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: shared}); err != nil {
		t.Fatal(err)
	}
	toolBody := `{"outer":` + shared + `,"detail":" composed tool decision"}`
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "tool", ToolCallID: "composed", ToolName: "codemode", Content: toolBody}); err != nil {
		t.Fatal(err)
	}
	var composed int
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM payloads WHERE codec=5").Scan(&composed); err != nil || composed == 0 {
		t.Fatalf("fixture did not compose a stored payload: %d: %v", composed, err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "composed tool decision", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 || page.Matches[0].Sequence != 2 {
		t.Fatalf("composed tool search: %+v: %v", page, err)
	}
	passage, err := s.ReadMemory(t.Context(), s.session.ID, 2, page.Matches[0].Offset, 128, nil)
	if err != nil || !strings.Contains(passage.Text, "composed tool decision") {
		t.Fatalf("composed tool read: %+v: %v", passage, err)
	}
	if _, err := s.db.ExecContext(t.Context(), "UPDATE payloads SET digest=zeroblob(32) WHERE codec IN (0,1,2)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadMemory(t.Context(), s.session.ID, 2, page.Matches[0].Offset, 128, nil); err == nil {
		t.Fatal("changed composition leaf was accepted")
	}
}

func TestLargeMemoryEventUsesItsStoredProjection(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	event := record.Event{Kind: "tool_succeeded", Operation: &tool.Operation{
		Name: "inspect_fixture", Status: "tool_succeeded", Result: strings.Repeat("x", 2<<20) + " unique event conclusion"}}
	if err := s.RecordEvent(t.Context(), s.session.ID, event); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "unique event conclusion", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 || page.Matches[0].Role != "outcome" {
		t.Fatalf("large event search: %+v: %v", page, err)
	}
	passage, err := s.ReadMemory(t.Context(), s.session.ID, 1, page.Matches[0].Offset, 128, nil)
	if err != nil || !strings.Contains(passage.Text, "unique event conclusion") {
		t.Fatalf("large event read: %+v: %v", passage, err)
	}
}

func TestLargeMemoryReadMasksCredentialAcrossLongControlRun(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	prefix := strings.Repeat("p", 2<<20)
	content := prefix + "credential" + strings.Repeat("\x01", 10000) + "-canary after"
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: content}); err != nil {
		t.Fatal(err)
	}
	var registry redaction.Registry
	if err := registry.Remember("credential-canary"); err != nil {
		t.Fatal(err)
	}
	passage, err := s.ReadMemory(t.Context(), s.session.ID, 1, len(prefix)+len("credential")+5000, 6000, registry.RedactRange)
	if err != nil || !strings.Contains(passage.Text, "[redacted]") || strings.Contains(passage.Text, "canary") {
		t.Fatalf("credential leaked at a large range boundary: %+v: %v", passage, err)
	}
}

func TestLargeMemoryIndexRollsBackCorruptSourceAndRetries(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	content := strings.Repeat("x", 2<<20) + " verified source"
	if err := s.AppendMessage(t.Context(), s.session.ID, model.Message{Role: "user", Content: content}); err != nil {
		t.Fatal(err)
	}
	var digest []byte
	if err := s.db.QueryRowContext(t.Context(), "SELECT digest FROM payloads").Scan(&digest); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(t.Context(), "UPDATE payloads SET digest=zeroblob(32)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SearchMemory(t.Context(), s.session.ID, "verified source", 0, 10, nil); err == nil {
		t.Fatal("corrupt source was indexed")
	}
	if _, err := s.db.ExecContext(t.Context(), "UPDATE payloads SET digest=?", digest); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), s.session.ID, "verified source", 0, 10, nil)
	if err != nil || len(page.Matches) != 1 {
		t.Fatalf("index retry after source repair: %+v: %v", page, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.ReadMemory(ctx, s.session.ID, 1, 0, 128, nil); err == nil {
		t.Fatal("canceled large read completed")
	}
}

func TestLargeMemoryFallbackRejectsBeforeHydrationAndReturnsReservation(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.RecordEvent(t.Context(), s.session.ID, record.Event{Kind: "tool_succeeded", Operation: &tool.Operation{Name: "inspect_fixture", Status: "tool_succeeded", Result: "small"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(t.Context(), "UPDATE tool_events SET memory_bytes=?", 128<<20); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.MemoryRecords(t.Context(), s.session.ID, 0, 1); err == nil {
		t.Fatal("oversized fallback was hydrated without admission")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	release, err := processmemory.AcquirePayload(ctx, processmemory.PayloadBytes)
	if err != nil {
		t.Fatalf("failed read retained a payload reservation: %v", err)
	}
	release()
}
