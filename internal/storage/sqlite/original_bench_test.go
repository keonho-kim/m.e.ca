// Purpose: Measure original read cost, storage size and sampled heap/RSS independently of model or browser latency.
// Pattern: Controlled original-view workload with deterministic stored output.
// Usage: go test ./internal/storage/sqlite -run '^$' -bench 'BenchmarkOriginalProjection' -benchtime=3x -benchmem.
// Related: internal/storage/sqlite/original.go, internal/storage/sqlite/tool_detail.go, internal/processmemory/resident_darwin.go.
package sqlite

import (
	"context"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func originalProjectionFixture(b *testing.B) (*Store, record.EventReference) {
	s := benchmarkPayloadStore(b)
	output := []byte(`{"Stdout":"` + strings.Repeat("x", 16<<20) + ` original conclusion","ExitCode":0}`)
	e := record.Event{Kind: "tool_succeeded", Text: "Inspection complete", CallID: "original", Call: &tool.Call{ID: "original", Name: "execute_command", Arguments: []byte(`{"command":"inspect"}`)}, Output: output}
	if err := s.RecordEvent(b.Context(), s.session.ID, e); err != nil {
		b.Fatal(err)
	}
	return s, record.EventReference{Session: s.session.ID, Sequence: 1}
}

func originalProjection(ctx context.Context, s *Store, reference record.EventReference) ([]byte, error) {
	memory := processmemory.NewPayloadLease()
	defer memory.Close()
	if reader, ok := any(s).(history.OriginalReader); ok {
		original, supported, err := reader.OpenOriginal(ctx, history.OriginalSource{Tool: reference, Field: history.OriginalOutput}, memory.Resize)
		if err != nil {
			return nil, err
		}
		if supported {
			defer original.Close()
			prefix := make([]byte, 0, 4096)
			err := original.Stream(ctx, func(piece []byte) error {
				take := min(4096-len(prefix), len(piece))
				prefix = append(prefix, piece[:take]...)
				return nil
			})
			return prefix, err
		}
	}
	event, err := s.ToolEvent(ctx, reference, history.ReadBounds{MaxBytes: 128 << 20, Reserve: memory.Resize})
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), event.Output[:min(len(event.Output), 4096)]...), nil
}

func BenchmarkOriginalProjectionCold(b *testing.B) {
	s, ref := originalProjectionFixture(b)
	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page, err := originalProjection(b.Context(), s, ref)
		if err != nil || len(page) != 4096 {
			b.Fatal(len(page), err)
		}
	}
}

func BenchmarkOriginalStorageFootprint(b *testing.B) {
	var total int64
	for i := 0; i < b.N; i++ {
		s, _ := originalProjectionFixture(b)
		if err := s.Close(); err != nil {
			b.Fatal(err)
		}
		info, err := os.Stat(s.path)
		if err != nil {
			b.Fatal(err)
		}
		total += info.Size()
	}
	b.ReportMetric(float64(total)/float64(b.N), "db_bytes")
}

func BenchmarkOriginalProjectionHeap(b *testing.B) {
	s, ref := originalProjectionFixture(b)
	runtime.GC()
	runtime.GC()
	debug.FreeOSMemory()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	startRSS, _ := processmemory.ResidentBytes()
	ctx, cancel := context.WithCancel(b.Context())
	type peak struct{ heap, rss uint64 }
	finished := make(chan peak, 1)
	go func() {
		value := peak{heap: before.HeapAlloc, rss: startRSS}
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			var now runtime.MemStats
			runtime.ReadMemStats(&now)
			value.heap = max(value.heap, now.HeapAlloc)
			rss, _ := processmemory.ResidentBytes()
			value.rss = max(value.rss, rss)
			select {
			case <-ctx.Done():
				finished <- value
				return
			case <-ticker.C:
			}
		}
	}()
	stop := sync.OnceValue(func() peak { cancel(); return <-finished })
	defer stop()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := originalProjection(b.Context(), s, ref); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	measured := stop()
	runtime.GC()
	debug.FreeOSMemory()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	b.ReportMetric(float64(measured.heap-before.HeapAlloc), "peak_heap_B")
	b.ReportMetric(float64(measured.rss), "peak_rss_B")
	b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)), "retained_heap_delta_B")
	endRSS, _ := processmemory.ResidentBytes()
	b.ReportMetric(float64(int64(endRSS)-int64(startRSS)), "retained_rss_delta_B")
}
