// Purpose: Transfer matching streamed Markdown rows to bounded completed display ownership.
// Pattern: Event-loop-owned lifecycle transition.
// Usage: Complete, Update and FinishStream end live state without reparsing unchanged source.
// Related: internal/tui/viewport/cache_budget.go, internal/tui/viewport/markdown_cache.go.
package viewport

import (
	"unsafe"

	"github.com/keonho-kim/meca/internal/tui/markdown"
)

// Complete moves a live projection into history. Source or presentation changes
// fall back to normal preparation; the old projection always releases ownership.
func (v *View) Complete(value Block, live *Block) {
	value.ID = v.Next + 1
	l := live.layout
	key := l.key
	key.id, key.spaceAfter = value.ID, value.SpaceAfter
	want := blockKey{value.Text, l.key.width, value.ID, value.Markdown, value.Thinking, value.Centered, value.SpaceAfter, value.Changes}
	if l.ready && key == want && (l.key.spaceAfter == value.SpaceAfter || value.SpaceAfter > 0) {
		if l.key.spaceAfter != value.SpaceAfter && l.total > l.trim {
			trailing := min(int(value.SpaceAfter), maxBoundaryBlanks)
			l.total += trailing - l.trailing
			l.trailing = trailing
		}
		l.key = key
		value.layout, value.visible = l, live.visible
		value.finishStream()
	}
	*live = Block{}
	v.AppendBlock(value)
}

func (b *Block) finishStream() {
	b.Streaming, b.live = false, false
	l := &b.layout
	if !b.visible || !l.ready || l.key != (blockKey{b.Text, l.key.width, b.ID, b.Markdown, b.Thinking, b.Centered, b.SpaceAfter, b.Changes}) {
		b.releaseParsed()
		return
	}
	// The stream and layout share rows. Keep the immutable result, dropping
	// mutable checkpoints and per-line metrics before giving it a final weight.
	b.stream = markdown.Stream{}
	l.metrics = nil
	l.parsedBytes = cap(l.parsed) * int(unsafe.Sizeof(markdown.Line{}))
	for _, row := range l.parsed {
		l.parsedBytes += row.RetainedBytes()
	}
	if b.cacheBytes() > displayCacheBudget {
		b.compactMarkdown()
		if b.cacheBytes() > displayCacheBudget {
			b.releaseParsed()
		}
	}
}
