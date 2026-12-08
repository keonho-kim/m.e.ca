// Purpose: Verify searchable original experience and bounded reads across index updates.
// Pattern: Repository behavior tests.
// Usage: go test ./internal/storage/sqlite -run '^TestMemorySearch'.
// Related: internal/storage/sqlite/memory_search.go, internal/storage/sqlite/memory_index.go.
package sqlite

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	teamchannel "github.com/keonho-kim/meca/internal/agent/team/channel"
	"github.com/keonho-kim/meca/internal/redaction"
)

func TestMemorySearchFindsHistoryAfterIndexCatchesUp(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	for _, content := range []string{"The storage decision is immutable snapshots.", "Later we chose selected context references."} {
		if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: content}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := s.SearchMemory(t.Context(), id, "immutable snapshots", 0, 10, nil)
	if err != nil || !page.Complete || len(page.Matches) != 1 || !strings.Contains(page.Matches[0].Excerpt, "immutable") {
		t.Fatalf("first search: %+v: %v", page, err)
	}
	if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "A later immutable snapshots note."}); err != nil {
		t.Fatal(err)
	}
	page, err = s.SearchMemory(t.Context(), id, "immutable snapshots", 0, 1, nil)
	if err != nil || page.Complete || len(page.Matches) != 1 || page.Cursor == 0 {
		t.Fatalf("first page: %+v: %v", page, err)
	}
	next, err := s.SearchMemory(t.Context(), id, "immutable snapshots", page.Cursor, 1, nil)
	if err != nil || !next.Complete || len(next.Matches) != 1 || next.Matches[0].Sequence == page.Matches[0].Sequence {
		t.Fatalf("next page: %+v: %v", next, err)
	}
	passage, err := s.ReadMemory(t.Context(), id, next.Matches[0].Sequence, 4, 7, nil)
	if err != nil || passage.Text != "storage" || passage.Next != 11 {
		t.Fatalf("bounded read: %+v: %v", passage, err)
	}
	info, err := os.Stat(s.path + ".memory-index")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("index permissions: %v: %v", info, err)
	}
}

func TestMemorySearchMasksCredentialAcrossPassageBoundary(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	secret := "credential-canary"
	if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "Earlier decision: " + secret + " belongs in the test record."}); err != nil {
		t.Fatal(err)
	}
	var registry redaction.Registry
	if err := registry.Remember(secret); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), id, "Earlier decision", 0, 10, registry.RedactRange)
	if err != nil || len(page.Matches) != 1 || strings.Contains(page.Matches[0].Excerpt, secret) {
		t.Fatalf("search leaked credential: %+v %v", page, err)
	}
	passage, err := s.ReadMemory(t.Context(), id, page.Matches[0].Sequence, 20, 7, registry.RedactRange)
	if err != nil || !strings.Contains(passage.Text, "[redacted]") || strings.Contains(passage.Text, "canary") {
		t.Fatalf("range leaked credential: %+v %v", passage, err)
	}
}

func TestMemorySearchFindsTextAcrossIndexedChunks(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	phrase := "경계에 걸친 메모리 검색"
	text := strings.Repeat("x", 16<<10-9) + phrase + " and later details"
	if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: text}); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), id, phrase, 0, 10, nil)
	if err != nil || len(page.Matches) == 0 || !strings.Contains(page.Matches[0].Excerpt, phrase) {
		t.Fatalf("cross-chunk search: %+v %v", page, err)
	}
	passage, err := s.ReadMemory(t.Context(), id, page.Matches[0].Sequence, page.Matches[0].Offset, 512, nil)
	if err != nil || !strings.Contains(passage.Text, phrase) {
		t.Fatalf("source passage: %+v %v", passage, err)
	}
}

func TestMemorySearchSupportsShortKoreanSubstring(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "저장방식을 다시 검토한다"}); err != nil {
		t.Fatal(err)
	}
	page, err := s.SearchMemory(t.Context(), id, "저장", 0, 10, nil)
	if err != nil || !page.Complete || len(page.Matches) != 1 || !strings.Contains(page.Matches[0].Excerpt, "저장방식") {
		t.Fatalf("short query: %+v %v", page, err)
	}
}

func TestMemorySearchShortKoreanQueryContinuesPastScanWindow(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "저장된 결정"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 70; i++ {
		if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "unrelated note"}); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.SearchMemory(t.Context(), id, "저장", 0, 10, nil)
	if err != nil || first.Complete || first.Cursor == 0 || len(first.Matches) != 0 {
		t.Fatalf("first scan: %+v: %v", first, err)
	}
	second, err := s.SearchMemory(t.Context(), id, "저장", first.Cursor, 10, nil)
	if err != nil || !second.Complete || len(second.Matches) != 1 {
		t.Fatalf("continued scan: %+v: %v", second, err)
	}
}

func TestMemoryMatchOffsetPreservesOriginalUTF8Coordinates(t *testing.T) {
	source := "prefixKhello suffix"
	if offset := memoryMatchOffset(source, "khello"); offset != len("prefix") {
		t.Fatalf("folded offset = %d, want %d", offset, len("prefix"))
	}
}

func TestMemoryReadRejectsOffsetInsideUTF8Rune(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	if err := s.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "메모리"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadMemory(t.Context(), id, 1, 1, 10, nil); err == nil {
		t.Fatal("expected invalid UTF-8 boundary")
	}
}

func TestMemorySearchConcurrentIndexCatchUpKeepsOneMatch(t *testing.T) {
	root := t.TempDir()
	sessions, err := OpenSessions(root)
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	writer, err := sessions.Create(t.Context(), project, project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = writer.Close() })
	id := writer.Session().ID
	if err := writer.AppendMessage(t.Context(), id, model.Message{Role: "user", Content: "concurrent memory origin"}); err != nil {
		t.Fatal(err)
	}
	reader, err := sessions.OpenRead(t.Context(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	var group sync.WaitGroup
	errors := make(chan error, 2)
	for _, store := range []*Store{writer, reader} {
		group.Go(func() {
			page, err := store.SearchMemory(t.Context(), id, "concurrent memory", 0, 10, nil)
			if err == nil && (len(page.Matches) != 1 || !page.Complete) {
				err = fmt.Errorf("unexpected concurrent search page: %+v", page)
			}
			errors <- err
		})
	}
	group.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestMemorySearchTeamPeersUsePrivateIndexesForSharedEvidence(t *testing.T) {
	root, first := teamStorage(t)
	member, err := root.CreateTeamAgent(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	second, err := root.OpenTeamAgent(t.Context(), member.Session)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = second.Close() })
	public, err := root.AppendTeamMessage(t.Context(), teamchannel.Message{From: "Hana", Text: "Shared memory decision for both peers"})
	if err != nil {
		t.Fatal(err)
	}
	for _, peer := range []*Store{first, second} {
		message := public.Context()
		if err := peer.CommitContext(t.Context(), peer.Session().ID, []record.Entry{{Message: &message}}, public.Sequence); err != nil {
			t.Fatal(err)
		}
		records, _, err := peer.MemoryRecords(t.Context(), peer.Session().ID, 0, 1<<62)
		if err != nil || len(records) != 1 || records[0].Role != "peer" {
			t.Fatalf("private memory source: %+v: %v", records, err)
		}
	}
	var group sync.WaitGroup
	errors := make(chan error, 2)
	for _, peer := range []*Store{first, second} {
		group.Go(func() {
			page, err := peer.SearchMemory(t.Context(), peer.Session().ID, "Shared memory decision", 0, 10, nil)
			if err == nil && (len(page.Matches) != 1 || page.Matches[0].Role != "peer") {
				err = fmt.Errorf("unexpected peer memory: %+v", page)
			}
			errors <- err
		})
	}
	group.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	if first.path == second.path {
		t.Fatal("team peers share a private session path")
	}
	for _, peer := range []*Store{first, second} {
		if _, err := os.Stat(peer.path + ".memory-index"); err != nil {
			t.Fatal(err)
		}
	}
}
