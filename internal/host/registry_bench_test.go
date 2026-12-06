// Purpose: Measure catalog reads, streaming response allocation and completed-call retention.
// Pattern: Controlled in-memory host workloads with explicit resource cleanup.
// Usage: go test ./internal/host -run '^$' -bench BenchmarkHost -benchmem.
// Related: internal/host/catalog.go, internal/host/calls.go.
package host

import (
	"fmt"
	"testing"

	"github.com/keonho-kim/meca/internal/provider/connection"
)

func BenchmarkHostCatalog(b *testing.B) {
	r, c := catalogFixture(b)
	b.Run("catalog", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got, _ := r.Catalog(); got != c {
				b.Fatal("catalog connection changed")
			}
		}
	})
	b.Run("model", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := r.Model(connection.ExternalRef{App: c.App, Version: c.Version, Ref: "chat-127"}); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkHostResponses(b *testing.B) {
	for _, size := range []int{1024, 1 << 20} {
		b.Run(fmt.Sprintf("%dKiB", size>>10), func(b *testing.B) {
			r := New()
			defer r.Close()
			connection, err := r.Register(Registration{Protocol: Protocol, App: "stream", Version: "v1"})
			if err != nil {
				b.Fatal(err)
			}
			payload := make([]byte, size)
			call, err := r.Begin(b.Context(), connection.ID, "model.generate", nil)
			if err != nil {
				b.Fatal(err)
			}
			var sequence uint64
			b.ReportAllocs()
			b.SetBytes(int64(size))
			for b.Loop() {
				if sequence == MaxSequences {
					call.Release()
					call, err = r.Begin(b.Context(), connection.ID, "model.generate", nil)
					if err != nil {
						b.Fatal(err)
					}
					sequence = 0
				}
				sequence++
				if err := r.Submit(Response{Connection: connection.ID, Call: call.ID, Sequence: sequence, Kind: "event", Payload: payload}); err != nil {
					b.Fatal(err)
				}
				if _, err := call.Next(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
			call.Release()
		})
	}
}
