// Purpose: Measure visible-history reads after long runs of private context records.
// Pattern: Controlled SQLite benchmark.
// Usage: go test ./internal/storage/sqlite -run '^$' -bench BenchmarkVisibleHistoryHidden -benchmem.
// Related: internal/storage/sqlite/timeline.go, internal/storage/sqlite/display_page.go.
package sqlite

import (
	"fmt"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
)

func BenchmarkVisibleHistoryHidden(b *testing.B) {
	for _, hidden := range []int{1000, 10000} {
		b.Run(fmt.Sprint(hidden), func(b *testing.B) {
			s := benchmarkPayloadStore(b)
			id := s.Session().ID
			if err := s.AppendMessage(b.Context(), id, model.Message{Role: "user", Content: "visible"}); err != nil {
				b.Fatal(err)
			}
			tx, err := s.db.BeginTx(b.Context(), nil)
			if err != nil {
				b.Fatal(err)
			}
			insertMessage, err := tx.PrepareContext(b.Context(), "INSERT INTO messages(body,role,raw_bytes,content_bytes,created_at) VALUES(?,?,?,?,?)")
			if err != nil {
				b.Fatal(err)
			}
			insertTimeline, err := tx.PrepareContext(b.Context(), "INSERT INTO timeline(kind,source_sequence) VALUES('message',?)")
			if err != nil {
				b.Fatal(err)
			}
			for i := 0; i < hidden; i++ {
				result, err := insertMessage.ExecContext(b.Context(), `{"role":"system","content":"hidden"}`, "system", 36, 6, "2026-01-01T00:00:00Z")
				if err != nil {
					b.Fatal(err)
				}
				sequence, err := result.LastInsertId()
				if err != nil {
					b.Fatal(err)
				}
				if _, err := insertTimeline.ExecContext(b.Context(), sequence); err != nil {
					b.Fatal(err)
				}
			}
			if err := insertMessage.Close(); err != nil {
				b.Fatal(err)
			}
			if err := insertTimeline.Close(); err != nil {
				b.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				b.Fatal(err)
			}
			b.Run("head", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if head, err := s.TimelineHead(b.Context(), id); err != nil || head != 1 {
						b.Fatal(err, head)
					}
				}
			})
			b.Run("page", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					page, err := s.displayPage(b.Context(), id, 1<<62, 1, 1<<20)
					if err != nil || len(page) != 1 || page[0].record.sequence != 1 {
						b.Fatal(err, page)
					}
				}
			})
		})
	}
}
