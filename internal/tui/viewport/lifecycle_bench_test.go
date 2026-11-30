// Purpose: Measure completed Markdown presentation and repeated reasoning fold costs.
// Pattern: Controlled display lifecycle benchmarks.
// Usage: go test ./internal/tui/viewport -run '^$' -bench 'Benchmark(CompletedLayout|ThinkingFold)' -benchmem.
// Related: internal/tui/viewport/transcript_index.go, internal/tui/viewport/details.go.
package viewport

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkCompletedLayout(b *testing.B) {
	for _, size := range []int{32 << 10, 128 << 10} {
		text := strings.Repeat("A **styled** paragraph with `code` and a useful explanation.\n\n", size/60+1)[:size]
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				v := View{Blocks: []Block{{Text: text, Markdown: true, ID: 1}}, Follow: true}
				var transcript Transcript
				transcript.Prepare(80, &v, nil)
				transcript.Window(max(0, transcript.Count()-24), 24)
			}
		})
	}
}

func BenchmarkThinkingFold(b *testing.B) {
	v := View{Follow: true, AutoCollapseThinking: true}
	text := strings.Repeat("A **styled** paragraph with `code` and a useful explanation.\n\n", 128)
	for i := range 100 {
		source := fmt.Sprintf("%d\n\n%s", i, text)
		v.AppendBlock(Block{Text: source, Details: source, Summary: "Thinking · collapsed", Reasoning: true, Thinking: true, Markdown: true})
	}
	var transcript Transcript
	transcript.Prepare(80, &v, nil)
	transcript.Window(max(0, transcript.Count()-24), 24)
	b.ReportAllocs()
	for b.Loop() {
		v.SetThinkingCollapsed(false)
		transcript.Prepare(80, &v, nil)
		transcript.Window(max(0, transcript.Count()-24), 24)
		v.SetThinkingCollapsed(true)
		transcript.Prepare(80, &v, nil)
		transcript.Window(max(0, transcript.Count()-24), 24)
	}
}
