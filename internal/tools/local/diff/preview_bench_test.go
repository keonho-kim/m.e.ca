// Purpose: Measure file preview generation across localized and complete changes.
// Pattern: File presentation benchmark.
// Usage: go test ./internal/tools/local/diff -run '^$' -bench BenchmarkPreview -benchmem.
// Related: internal/tools/local/diff/diff.go, internal/tools/local/diff/match.go.
package diff

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkPreview(b *testing.B) {
	var source strings.Builder
	for i := range 8192 {
		fmt.Fprintf(&source, "line %d: unchanged source content\n", i)
	}
	before := []byte(source.String())
	after := []byte(strings.Replace(source.String(), "line 4096:", "changed 4096:", 1))
	for _, test := range []struct {
		name          string
		before, after []byte
	}{
		{"SmallEdit", before, after},
		{"Create", nil, after},
		{"Replace", []byte(strings.Repeat("old\n", 300)), []byte(strings.Repeat("new\n", 300))},
	} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if Preview("file", test.before, test.after, test.before != nil, true) == "" {
					b.Fatal("empty preview")
				}
			}
		})
	}
}
