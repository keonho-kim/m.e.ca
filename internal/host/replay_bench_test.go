// Purpose: Measure heap and RSS retained by the maximum completed-call replay window.
// Pattern: Fixed-size end-to-end registry workload with post-GC resource samples.
// Usage: go test ./internal/host -run '^$' -bench BenchmarkReplayRetention -benchtime=1x -benchmem.
// Related: internal/host/calls.go, internal/processmemory/resident_darwin.go.
package host

import (
	"runtime"
	"testing"

	"github.com/keonho-kim/meca/internal/processmemory"
)

func BenchmarkReplayRetention(b *testing.B) {
	for range b.N {
		runtime.GC()
		var before, retained, closed runtime.MemStats
		runtime.ReadMemStats(&before)
		rssBefore, err := processmemory.ResidentBytes()
		if err != nil {
			b.Fatal(err)
		}
		r := New()
		c, err := r.Register(Registration{Protocol: Protocol, App: "replay", Version: "v1"})
		if err != nil {
			b.Fatal(err)
		}
		for range 128 {
			call, err := r.Begin(b.Context(), c.ID, "model.generate", nil)
			if err != nil {
				b.Fatal(err)
			}
			for sequence := uint64(1); sequence <= MaxSequences; sequence++ {
				kind := "event"
				if sequence == MaxSequences {
					kind = "done"
				}
				if err := r.Submit(Response{Connection: c.ID, Call: call.ID, Sequence: sequence, Kind: kind}); err != nil {
					b.Fatal(err)
				}
				if _, err := call.Next(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
			call.Release()
		}
		runtime.GC()
		runtime.ReadMemStats(&retained)
		rss, err := processmemory.ResidentBytes()
		if err != nil {
			b.Fatal(err)
		}
		b.ReportMetric(float64(int64(retained.HeapAlloc)-int64(before.HeapAlloc)), "retained-B")
		b.ReportMetric(float64(int64(rss)-int64(rssBefore)), "rss-delta-B")
		r.Close()
		runtime.GC()
		runtime.ReadMemStats(&closed)
		b.ReportMetric(float64(int64(closed.HeapAlloc)-int64(before.HeapAlloc)), "closed-B")
		runtime.KeepAlive(r)
	}
}
