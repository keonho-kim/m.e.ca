// Purpose: Measure static label lookup and formatted queue captions on the terminal render path.
// Pattern: Focused presentation microbenchmarks.
// Usage: go test ./internal/tui/locale -run '^$' -bench BenchmarkLocale -benchmem.
// Related: internal/tui/locale/locale.go, internal/tui/composer/queue/projection.go.
package locale

import "testing"

var benchmarkText string

func BenchmarkLocaleText(b *testing.B) {
	for b.Loop() {
		benchmarkText = English.Text("INPUT")
	}
}

func BenchmarkLocaleFormat(b *testing.B) {
	for b.Loop() {
		benchmarkText = English.Format("Queued (%d)", 1234)
	}
}
