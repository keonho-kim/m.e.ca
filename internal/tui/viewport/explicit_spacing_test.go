// Purpose: Keep Markdown and diff content readable and copyable across blank rows.
// Pattern: Presentation boundary regression tests.
// Usage: go test ./internal/tui/viewport -run TestExplicitSpacing.
// Related: internal/tui/viewport/block_layout.go, internal/tui/viewport/block_window.go, internal/tui/viewport/update.go.
package viewport

import (
	"strings"
	"testing"
)

func TestExplicitSpacingDoesNotInventRowsForInvisibleMarkdown(t *testing.T) {
	for _, source := range []string{"[ref]: https://example.com", "[ref]: https://example.com\n"} {
		block := Block{Text: source, Markdown: true, SpaceAfter: 2}
		if rows := block.Window(80, 0, 5); len(rows) != 0 {
			t.Fatalf("invisible Markdown produced display padding: %+v", rows)
		}
		if block.Text != source {
			t.Fatal("original Markdown was changed")
		}
		block.Text += "\n[visible][ref]"
		rows := block.Window(80, 0, block.Count(80))
		if len(rows) == 0 || !strings.Contains(rows[0].Text, "visible") {
			t.Fatalf("later visible content was lost: %+v", rows)
		}
	}
}

func TestExplicitSpacingPreservesDiffAndCopyOffsets(t *testing.T) {
	source := "\n  edit_file\n\n    +added\n\n\n"
	start := strings.Index(source, "    +added")
	block := Block{Text: source, SpaceAfter: 2, Changes: &Changes{
		Source: source, Ranges: []ChangeRange{{Start: start, End: start + len("    +added"), Kind: '+'}},
	}}
	rows := block.Window(80, 0, block.Count(80))
	for _, row := range rows {
		if row.Text == "    +added" && row.Change == '+' && row.Copy.Row.Start == start {
			return
		}
	}
	t.Fatalf("diff text lost its source offset: %+v", rows)
}

func TestMarkdownRemainsReadableAfterPaddingWindow(t *testing.T) {
	for _, source := range []string{"**result**", strings.Repeat("**result**\n\n", 12000)} {
		block := Block{Text: source, Markdown: true, SpaceAfter: 2}
		count := block.Count(80)
		block.releaseParsed()
		block.Window(80, count-2, 2)
		if rows := block.Window(80, 0, 1); len(rows) != 1 || rows[0].Text != "result" {
			t.Fatalf("cold source no longer restores: %+v", rows)
		}
	}
}
