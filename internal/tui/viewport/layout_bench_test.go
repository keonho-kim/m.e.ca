// Purpose: Measure visible preparation separately from the input frame and retained display resources.
// Pattern: Controlled cold-worker benchmarks over immutable source snapshots.
// Usage: go test ./internal/tui/viewport -run '^$' -bench BenchmarkVisibleFoldPreparation -benchmem.
// Related: internal/tui/viewport/layout_request.go, internal/tui/viewport/fold_bench_test.go.
package viewport

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkVisibleFoldPreparation(b *testing.B) {
	for _, reasoning := range []bool{false, true} {
		for _, repeats := range []int{2048, 65536} {
			b.Run(fmt.Sprintf("thinking=%t/repeats=%d", reasoning, repeats), func(b *testing.B) {
				text := strings.Repeat("A **styled** paragraph with `code` and a useful explanation.\n\n", repeats)
				view := View{Follow: true}
				view.AppendBlock(Block{Summary: "summary", Details: text, Markdown: reasoning, Reasoning: reasoning, Thinking: reasoning})
				var transcript Transcript
				transcript.Prepare(80, &view, nil)
				transcript.Window(transcript.Start(&view, 24), 24)
				request := transcript.PendingLayout()
				if request == nil {
					b.Fatal("missing deferred source")
				}
				b.ReportAllocs()
				retained := 0
				for b.Loop() {
					result, err := request.Prepare(b.Context())
					if err != nil {
						b.Fatal(err)
					}
					retained = result.block.cacheBytes()
				}
				b.ReportMetric(float64(retained), "retained-B")
			})
		}
	}
}
