// Purpose: Measure release restoration among many committed tool events.
// Pattern: Controlled repository benchmark.
// Usage: go test ./internal/storage/sqlite -run '^$' -bench BenchmarkContextReleaseLookup -benchmem.
// Related: internal/storage/sqlite/context_release.go, internal/storage/sqlite/schema.go.
package sqlite

import (
	"errors"
	"testing"
)

func BenchmarkContextReleaseLookup(b *testing.B) {
	s := benchmarkPayloadStore(b)
	transaction, err := s.db.BeginTx(b.Context(), nil)
	if err != nil {
		b.Fatal(err)
	}
	defer transaction.Rollback()
	events, err := transaction.PrepareContext(b.Context(), "INSERT INTO tool_events(body,raw_bytes,kind,created_at) VALUES(?,?,?,?)")
	if err != nil {
		b.Fatal(err)
	}
	timeline, err := transaction.PrepareContext(b.Context(), "INSERT INTO timeline(kind,source_sequence) VALUES('event',?)")
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 10000; i++ {
		body := []byte(`{"operation":{"Name":"inspect_fixture"}}`)
		if i == 5000 {
			body = []byte(`{"operation":{"Name":"release_context"},"call":{"arguments":{"message_ids":["released-result"]}}}`)
		}
		inserted, err := events.ExecContext(b.Context(), body, len(body), "tool_succeeded", "2026-01-01T00:00:00Z")
		if err != nil {
			b.Fatal(err)
		}
		sequence, err := inserted.LastInsertId()
		if err != nil {
			b.Fatal(err)
		}
		position, err := timeline.ExecContext(b.Context(), sequence)
		if err != nil {
			b.Fatal(err)
		}
		if i == 5000 {
			line, err := position.LastInsertId()
			if err != nil {
				b.Fatal(err)
			}
			if _, err := transaction.ExecContext(b.Context(), "INSERT INTO context_releases(timeline_sequence,message_id) VALUES(?,?)", line, "released-result"); err != nil {
				b.Fatal(err)
			}
		}
	}
	if err := errors.Join(events.Close(), timeline.Close()); err != nil {
		b.Fatal(err)
	}
	if err := transaction.Commit(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ids, err := s.ContextReleaseIDs(b.Context(), s.Session().ID, 0)
		if err != nil || len(ids) != 1 || ids[0] != "released-result" {
			b.Fatal(err, ids)
		}
	}
}
