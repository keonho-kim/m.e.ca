// Purpose: Keep bounded newly measured Markdown until the frame selects its visible window.
// Pattern: Transcript-owned temporary cache lifetime.
// Usage: Prepare retains measured blocks; Window or the next Prepare releases hidden results.
// Related: internal/tui/viewport/transcript_index.go, internal/tui/viewport/cache_budget.go.
package viewport

func (t *Transcript) retainPrepared(block *Block) {
	weight := block.cacheBytes()
	if weight == 0 {
		return
	}
	if weight > displayCacheBudget {
		block.compactMarkdown()
		weight = block.cacheBytes()
		if weight > displayCacheBudget {
			block.releaseParsed()
			return
		}
	}
	for t.preparedBytes+weight > displayCacheBudget {
		old := t.prepared[t.preparedHead]
		t.preparedBytes -= old.cacheBytes()
		old.releaseParsed()
		t.prepared[t.preparedHead] = nil
		t.preparedHead++
	}
	t.prepared = append(t.prepared, block)
	t.preparedBytes += weight
}

func (t *Transcript) releasePrepared() {
	for _, block := range t.prepared {
		if block != nil && !block.visible && !block.live {
			block.releaseParsed()
		}
	}
	clear(t.prepared)
	t.prepared = t.prepared[:0]
	t.preparedHead, t.preparedBytes = 0, 0
}
