// Purpose: Verify large Markdown documents preserve visible rows and original content.
// Pattern: Window and reflow tests.
// Usage: go test ./internal/tui/viewport.
// Related: internal/tui/viewport/markdown_walk.go, internal/tui/markdown/render_packed.go.
package viewport

import (
	"strconv"
	"strings"
	"testing"
)

func TestDenseMarkdownPreservesLastRows(t *testing.T) {
	text := "```\n" + strings.Repeat("\n", 256<<10) + "```"
	block := Block{Text: text, Markdown: true}
	count := block.Count(80)
	rows := block.Window(80, count-2, 2)
	if count != 256<<10 || len(rows) != 2 || rows[0].Text != "│ " || block.Text != text {
		t.Fatal("code rows or original changed", count)
	}
}

func TestSparseMarkdownWindowsPreserveLargeOriginal(t *testing.T) {
	var source strings.Builder
	source.WriteString("```\n")
	for i := range 500000 {
		source.WriteString(strconv.Itoa(i))
		source.WriteByte('\n')
	}
	source.WriteString("```")
	text := source.String()
	block := Block{Text: text, Markdown: true}
	count := block.Count(80)
	if !block.layout.sparse || count != 500000 {
		t.Fatal("large document did not select bounded sparse rows", count)
	}
	last := block.Window(80, count-1, 1)
	first := block.Window(80, 0, 1)
	if len(last) != 1 || last[0].Text != "│ 499999" || len(first) != 1 || first[0].Text != "│ 0" {
		t.Fatal("sparse scrolling changed code contents")
	}
	if block.layout.parsed != nil || block.layout.packed != nil || block.Text != text {
		t.Fatal("sparse window retained complete rows or changed the original")
	}
	block.releaseParsed()
	if block.layout.plan != nil || block.cacheBytes() != 0 {
		t.Fatal("inactive block retained its plan")
	}
	if rows := block.Window(80, 0, 1); len(rows) != 1 || rows[0].Text != "│ 0" || block.layout.plan == nil {
		t.Fatal("reactivated block did not rebuild its bounded plan")
	}
	if rows := block.Window(10, count-1, 1); len(rows) != 1 || rows[0].Text != "│ 499999" {
		t.Fatal("resize changed code content")
	}
}
