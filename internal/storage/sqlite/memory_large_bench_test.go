// Purpose: Measure large message/event memory reads and existing large-message write cost.
// Pattern: Controlled repository benchmark.
// Usage: go test ./internal/storage/sqlite -run '^$' -bench 'BenchmarkSavedMemory(Large|Huge)' -benchmem.
// Related: internal/storage/sqlite/memory_search.go, internal/storage/sqlite/memory_index.go.
package sqlite

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/redaction"
)

func BenchmarkSavedMemoryLargeSource(b *testing.B) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	text := strings.Repeat("ordinary historical context ", 300000) + " unique large record decision"
	offset := len(text) - len("unique large record decision")
	if err := s.AppendMessage(b.Context(), id, model.Message{Role: "user", Content: text}); err != nil {
		b.Fatal(err)
	}
	if source, err := s.largeMemorySource(b.Context(), 1); err != nil || source == nil {
		b.Fatalf("large source was not admitted: %v", err)
	}
	text = ""
	runtime.GC()
	var registry redaction.Registry
	for _, name := range []string{"cold_search", "warm_search", "range_read", "warm_search_masked", "range_read_masked"} {
		b.Run(name, func(b *testing.B) {
			if name != "cold_search" {
				if _, err := s.SearchMemory(b.Context(), id, "unique large record decision", 0, 1, nil); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var mask func(string, int, int) (string, error)
				if strings.HasSuffix(name, "_masked") {
					mask = registry.RedactRange
				}
				switch name {
				case "range_read", "range_read_masked":
					passage, err := s.ReadMemory(b.Context(), id, 1, offset, 64, mask)
					if err != nil || !strings.Contains(passage.Text, "unique large record decision") {
						b.Fatal(err, passage)
					}
				default:
					if name == "cold_search" {
						if err := os.Remove(s.path + ".memory-index"); err != nil && !os.IsNotExist(err) {
							b.Fatal(err)
						}
					}
					page, err := s.SearchMemory(b.Context(), id, "unique large record decision", 0, 1, mask)
					if err != nil || len(page.Matches) != 1 {
						b.Fatal(err, page)
					}
				}
			}
		})
	}
}

func BenchmarkSavedMemoryLargeEvent(b *testing.B) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	text := strings.Repeat("x", 8<<20) + " unique event conclusion"
	event := record.Event{Kind: "tool_succeeded", Operation: &tool.Operation{Name: "inspect_fixture", Status: "tool_succeeded", Result: text}}
	if err := s.RecordEvent(b.Context(), id, event); err != nil {
		b.Fatal(err)
	}
	text, event.Operation.Result = "", ""
	page, err := s.SearchMemory(b.Context(), id, "unique event conclusion", 0, 1, nil)
	if err != nil || len(page.Matches) != 1 {
		b.Fatal(err, page)
	}
	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		passage, err := s.ReadMemory(b.Context(), id, 1, page.Matches[0].Offset, 128, nil)
		if err != nil || !strings.Contains(passage.Text, "unique event conclusion") {
			b.Fatal(err, passage)
		}
	}
}

func BenchmarkSavedMemoryHugeRead(b *testing.B) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	text := strings.Repeat("x", 32<<20) + " huge memory conclusion"
	if err := s.AppendMessage(b.Context(), id, model.Message{Role: "user", Content: text}); err != nil {
		b.Fatal(err)
	}
	text = ""
	page, err := s.SearchMemory(b.Context(), id, "huge memory conclusion", 0, 1, nil)
	if err != nil || len(page.Matches) != 1 {
		b.Fatal(err, page)
	}
	runtime.GC()
	var registry redaction.Registry
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		passage, err := s.ReadMemory(b.Context(), id, 1, page.Matches[0].Offset, 128, registry.RedactRange)
		if err != nil || !strings.Contains(passage.Text, "huge memory conclusion") {
			b.Fatal(err, passage)
		}
	}
}

func BenchmarkSavedMemoryHugeWrite(b *testing.B) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	text := strings.Repeat("x", 32<<20) + " huge memory conclusion"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := s.AppendMessage(b.Context(), id, model.Message{Role: "user", Content: text}); err != nil {
			b.Fatal(err)
		}
	}
}
