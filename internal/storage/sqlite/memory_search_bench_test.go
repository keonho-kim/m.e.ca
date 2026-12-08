// Purpose: Measure first and repeated saved-memory searches over the same committed history.
// Pattern: Controlled repository benchmark.
// Usage: go test ./internal/storage/sqlite -run '^$' -bench BenchmarkSavedMemorySearch -benchmem.
// Related: internal/storage/sqlite/memory_index.go, internal/storage/sqlite/memory_search.go.
package sqlite

import (
	"os"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/redaction"
)

func BenchmarkSavedMemorySearch(b *testing.B) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	for i := 0; i < 256; i++ {
		text := strings.Repeat("ordinary conversation context ", 40)
		if i == 100 {
			text += " unique archived decision "
		}
		if err := s.AppendMessage(b.Context(), id, model.Message{Role: "user", Content: text}); err != nil {
			b.Fatal(err)
		}
	}
	for _, name := range []string{"cold", "warm"} {
		b.Run(name, func(b *testing.B) {
			if name == "warm" {
				if _, err := s.SearchMemory(b.Context(), id, "unique archived decision", 0, 10, nil); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if name == "cold" {
					if err := os.Remove(s.path + ".memory-index"); err != nil && !os.IsNotExist(err) {
						b.Fatal(err)
					}
				}
				page, err := s.SearchMemory(b.Context(), id, "unique archived decision", 0, 10, nil)
				if err != nil || len(page.Matches) != 1 {
					b.Fatal(err, len(page.Matches))
				}
			}
		})
	}
}

func BenchmarkSavedMemorySearchRepeatedSource(b *testing.B) {
	for _, test := range []struct {
		name   string
		copies int
		masked bool
	}{
		{name: "below_stream_threshold", copies: 48},
		{name: "above_stream_threshold", copies: 96},
		{name: "above_stream_threshold_masked", copies: 96, masked: true},
	} {
		b.Run(test.name, func(b *testing.B) { benchmarkRepeatedMemorySource(b, test.copies, test.masked) })
	}
}

func benchmarkRepeatedMemorySource(b *testing.B, copies int, masked bool) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	text := strings.Repeat(strings.Repeat("ordinary context ", 1000)+" repeated archived decision ", copies)
	var registry redaction.Registry
	var mask func(string, int, int) (string, error)
	if masked {
		mask = registry.RedactRange
	}
	if err := s.AppendMessage(b.Context(), id, model.Message{Role: "user", Content: text}); err != nil {
		b.Fatal(err)
	}
	if _, err := s.SearchMemory(b.Context(), id, "repeated archived decision", 0, 20, nil); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page, err := s.SearchMemory(b.Context(), id, "repeated archived decision", 0, 20, mask)
		if err != nil || len(page.Matches) != 20 {
			b.Fatal(err, len(page.Matches))
		}
	}
}
