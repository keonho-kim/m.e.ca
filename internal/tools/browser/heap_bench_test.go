// Purpose: Observe browser heap under repeated concurrent large captures without a machine-dependent pass threshold.
// Pattern: Diagnostic benchmark with joined sampler and session workers.
// Usage: go test ./internal/tools/browser -run '^$' -bench '^BenchmarkBrowserObservationHeap$' -benchtime=128x -benchmem.
// Related: internal/tools/browser/results.go, internal/tools/browser/memory_bench_test.go.
package browser

import (
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/metrics"
	"strings"
	"sync"
	"testing"
	"time"
)

func BenchmarkBrowserObservationHeap(b *testing.B) {
	for _, workers := range []int{1, 8} {
		b.Run(fmt.Sprintf("workers-%d", workers), func(b *testing.B) {
			raw, _ := json.Marshal(map[string]string{"text": strings.Repeat("x", 3<<20)})
			sessions := make([]*Session, workers)
			for i := range sessions {
				sessions[i] = New("", "", func(text string) string { return text }, nil, nil)
				sessions[i].work = b.TempDir()
			}
			// Drain encoding/json's setup pools before taking the baseline.
			runtime.GC()
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			stop, sampled := make(chan struct{}), make(chan uint64, 1)
			go func() {
				ticker := time.NewTicker(2 * time.Millisecond)
				defer ticker.Stop()
				peak := before.HeapAlloc
				sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
				for {
					select {
					case <-ticker.C:
						metrics.Read(sample)
						peak = max(peak, sample[0].Value.Uint64())
					case <-stop:
						sampled <- peak
						return
					}
				}
			}()
			b.SetBytes(int64(len(raw) * workers))
			b.ReportAllocs()
			b.ResetTimer()
			var group sync.WaitGroup
			for _, s := range sessions {
				group.Go(func() {
					for range b.N {
						if _, err := s.store(raw, 0); err != nil {
							b.Error(err)
							return
						}
					}
				})
			}
			group.Wait()
			b.StopTimer()
			close(stop)
			peak := <-sampled
			runtime.GC()
			runtime.ReadMemStats(&after)
			runtime.KeepAlive(sessions)
			runtime.KeepAlive(raw)
			b.ReportMetric(float64(peak-before.HeapAlloc), "peak-B")
			b.ReportMetric(float64(int64(after.HeapAlloc)-int64(before.HeapAlloc)), "retained-B")
			b.Logf("total_alloc=%d bytes; sampled_heap_peak_delta=%d bytes; retained_heap_delta=%d bytes; mallocs=%d; GC_cycles=%d", after.TotalAlloc-before.TotalAlloc, peak-before.HeapAlloc, int64(after.HeapAlloc)-int64(before.HeapAlloc), after.Mallocs-before.Mallocs, after.NumGC-before.NumGC)
		})
	}
}
