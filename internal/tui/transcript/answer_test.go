// Purpose: Preserve original answer text and rendered spacing without copying the response body.
// Pattern: Presentation contract tests and allocation benchmark.
// Usage: Transcript tests compare visible text and measure answer projection.
// Related: internal/tui/transcript/messages.go, internal/tui/viewport/block_layout.go.
package transcript

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func TestAnswerPreservesSourceAndSpacing(t *testing.T) {
	for _, text := range []string{"text", "text\n", "text\n\n\n\n", "## Heading\n\nparagraph", "```go\nvar n = 1\n```", "- one\n- two", "한글 😀\n\n", "   \n\t"} {
		block := Answer(text)
		if block.Text != text {
			t.Fatalf("answer projection changed source %q", text)
		}
		spaced := viewport.Block{Text: strings.TrimRight(text, "\n") + "\n\n", Markdown: true}
		visible := func(block *viewport.Block) []string {
			var rows []string
			for _, line := range block.Window(40, 0, block.Count(40)) {
				rows = append(rows, line.Text)
			}
			return rows
		}
		if !slices.Equal(visible(&block), visible(&spaced)) {
			t.Fatalf("answer spacing changed for %q", text)
		}
	}
}

func BenchmarkAnswerProjection(b *testing.B) {
	for _, size := range []int{128 << 10, 1 << 20} {
		text := strings.Repeat("answer ", size/7+1)[:size]
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				block := Answer(text)
				if block.Text == "" {
					b.Fatal("empty projection")
				}
			}
		})
	}
}
