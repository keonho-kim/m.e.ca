// Purpose: Measure cold and repeated fold frames over the same large source blocks.
// Pattern: Controlled presentation benchmarks with fixture setup outside measured work.
// Usage: go test ./internal/tui/viewport -run '^$' -bench BenchmarkFoldFrame -benchmem.
// Related: internal/tui/viewport/details.go, internal/tui/viewport/transcript_index.go.
package viewport

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkFoldFrame(b *testing.B) {
	for _, reasoning := range []bool{false, true} {
		kind := "tool"
		if reasoning {
			kind = "thinking"
		}
		for _, cold := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/cold=%t", kind, cold), func(b *testing.B) {
				text := strings.Repeat("A **styled** paragraph with `code` and a useful explanation.\n\n", 2048)
				view := View{Follow: true, Collapsed: !reasoning, AutoCollapseThinking: reasoning}
				for index := range 32 {
					view.AppendBlock(Block{Summary: "summary", Details: fmt.Sprintf("%d\n%s", index, text), Markdown: reasoning, Reasoning: reasoning, Thinking: reasoning})
				}
				var transcript Transcript
				render := func(collapsed bool) {
					if reasoning {
						view.SetThinkingCollapsed(collapsed)
					} else if view.Collapsed != collapsed {
						view.ToggleDetails()
					}
					transcript.Prepare(80, &view, nil)
					transcript.Window(transcript.Start(&view, 24), 24)
				}
				render(true)
				if !cold {
					render(false)
					// A completed visible preparation precedes repeated user toggles.
					visible := &view.Blocks[len(view.Blocks)-1]
					visible.layout = blockLayout{}
					visible.Count(80)
					transcript = Transcript{}
					render(false)
					render(true)
				}
				b.ReportAllocs()
				for b.Loop() {
					if cold {
						b.StopTimer()
						for i := range view.Blocks {
							view.Blocks[i].layout = blockLayout{}
							view.Blocks[i].foldLayout = nil
						}
						b.StartTimer()
					}
					render(false)
					render(true)
				}
			})
		}
	}
}
