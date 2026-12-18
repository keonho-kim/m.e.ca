// Purpose: Verify large Markdown documents preserve visible rows and original content.
// Pattern: Window and reflow tests.
// Usage: go test ./internal/tui/viewport.
// Related: internal/tui/viewport/markdown_walk.go, internal/tui/markdown/render_packed.go.
package viewport

import (
	"strings"
	"testing"
)

func TestLargeCodeBlockKeepsVisibleRows(t *testing.T) {
	// Cross the 128 KiB large-document threshold with repeated blank rows.
	const blanks = 128 << 10
	text := "```\nfirst\n" + strings.Repeat("\n", blanks) + "last\n```"
	block := Block{Text: text, Markdown: true}
	count := block.Count(80)
	rows := block.Window(80, count-2, 2)
	if count != blanks+2 || len(rows) != 2 || rows[0].Text != "│ " || rows[1].Text != "│ last" {
		t.Fatal("lost blank lines or last code row", count, rows)
	}
	block.releaseParsed()
	if block.cacheBytes() != 0 || block.Text != text {
		t.Fatal("releasing the display cache retained rows or changed the original")
	}
	if rows := block.Window(80, 0, 1); len(rows) != 1 || rows[0].Text != "│ first" {
		t.Fatal("reopened block lost the first code row")
	}
	if rows := block.Window(10, count-1, 1); len(rows) != 1 || rows[0].Text != "│ last" {
		t.Fatal("resize changed code content")
	}
}
