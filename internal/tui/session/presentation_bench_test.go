// Purpose: Measure draft classification, stream phase checks and live-to-history presentation costs.
// Pattern: Controlled warm-render and completion benchmarks.
// Usage: go test ./internal/tui/session -run '^$' -bench 'Benchmark(FooterDraft|StreamPhase|LiveHandoff)' -benchmem.
// Related: internal/tui/session/layout.go, internal/tui/session/chat_state.go, internal/tui/session/chat_projection.go.
package session

import (
	"fmt"
	"strings"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func BenchmarkFooterDraft(b *testing.B) {
	for _, size := range []int{64, 128 << 10, 1 << 20} {
		text := strings.Repeat("한글 입력 ", size/len("한글 입력 "))
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			a := screenFixture(b)
			a.compose.editor.Set(text)
			a.footerLayout(80, 24)
			b.ReportAllocs()
			for b.Loop() {
				a.footerLayout(80, 24)
			}
		})
	}
}

func BenchmarkStreamPhase(b *testing.B) {
	for _, source := range []struct{ name, text string }{
		{"normal128KiB", strings.Repeat("paragraph text.\n", 8192)},
		{"spaces128KiB", strings.Repeat(" ", 128<<10)},
		{"spaces8MiB", strings.Repeat(" ", 8<<20)},
	} {
		b.Run(source.name, func(b *testing.B) {
			a := screenFixture(b)
			a.chat.output.AutoCollapseThinking = true
			a.chat.setStream(source.text, "Still thinking")
			a.chatLayout(80)
			b.ReportAllocs()
			for b.Loop() {
				a.chatLayout(80).Count()
			}
		})
	}
}

func BenchmarkLiveHandoff(b *testing.B) {
	for _, size := range []int{32 << 10, 128 << 10} {
		text := strings.Repeat("A **styled** paragraph with `code` and a useful explanation.\n\n", size/60+1)[:size]
		for _, kind := range []string{"thinking", "progress"} {
			b.Run(fmt.Sprintf("%s/%d", kind, size), func(b *testing.B) {
				a := screenFixture(b)
				event := runrecord.Event{Kind: kind}
				if kind == "thinking" {
					event.Thinking = text
				} else {
					event.Text = text
				}
				b.ReportAllocs()
				for b.Loop() {
					b.StopTimer()
					a.chat.output = viewport.View{Follow: true}
					a.chat.chatProjection = chatProjection{}
					a.chat.setStream(event.Text, event.Thinking)
					live := a.chatLayout(80)
					live.Window(max(0, live.Count()-24), 24)
					b.StartTimer()
					a.receiveRuntime(&event)
					done := a.chatLayout(80)
					done.Window(max(0, done.Count()-24), 24)
				}
			})
		}
	}
}
