// Purpose: Measure streaming JSON verification independently of source size and SQLite I/O.
// Pattern: Controlled content benchmark.
// Usage: go test ./internal/storage/content -run '^$' -bench BenchmarkStreamRawJSON -benchmem.
// Related: internal/storage/content/stream_text.go, internal/storage/content/stream_raw.go.
package content

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

func BenchmarkStreamRawJSON(b *testing.B) {
	for _, size := range []int{1 << 20, 16 << 20} {
		b.Run(strconv.Itoa(size>>20)+"MiB", func(b *testing.B) {
			body := []byte(`{"body":"` + strings.Repeat("x", size) + `"}`)
			id := ID(body)
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := StreamText(b.Context(), 0, len(body), id, bytes.NewReader(body), true, nil, func([]byte) error { return nil }); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
