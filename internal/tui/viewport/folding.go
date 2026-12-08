// Purpose: Switch folded presentation while preserving lightweight source-bound height indexes.
// Pattern: Event-loop-owned display state transition.
// Usage: View.showDetails selects the original or summary before transcript preparation.
// Related: internal/tui/viewport/details.go, internal/tui/viewport/block_layout.go.
package viewport

func (b *Block) showFolded(text string) {
	if b.Text == text {
		return
	}
	b.layout.failure = ""
	if b.foldLayout != nil {
		b.foldLayout.failure = ""
	}
	if b.Text != b.Summary && text != b.Summary {
		b.Text = text
		return
	}
	// Hidden content retains only its sparse index. The next prepare validates
	// source, width and presentation before reusing either side of the fold.
	b.releaseParsed()
	if b.foldLayout != nil {
		b.layout, *b.foldLayout = *b.foldLayout, b.layout
	} else if b.layout.ready {
		previous := b.layout
		b.foldLayout = &previous
		b.layout = blockLayout{}
	}
	b.Text = text
}
