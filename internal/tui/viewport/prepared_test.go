// Purpose: Verify prepared Markdown survives measurement and folding without losing source or cache bounds.
// Pattern: Display lifecycle contract tests.
// Usage: Viewport tests exercise the same prepare/window sequence as terminal rendering.
// Related: internal/tui/viewport/transcript_index.go, internal/tui/viewport/details.go.
package viewport

import (
	"reflect"
	"strings"
	"testing"
)

func TestTranscriptKeepsMeasuredMarkdownForVisibleWindow(t *testing.T) {
	text := strings.Repeat("A **styled** paragraph with `code`.\n\n", 4000)
	v := View{Follow: true}
	v.AppendBlock(Block{Text: text, Markdown: true})
	var transcript Transcript
	transcript.Prepare(80, &v, nil)
	prepared := v.Blocks[0].layout.packed
	if prepared == nil {
		t.Fatal("measured document was discarded before its visible window")
	}
	start := transcript.Count() - 24
	rows := transcript.Window(start, 24)
	if len(rows) != 24 || v.Blocks[0].layout.packed != prepared {
		t.Fatal("visible window rebuilt the measured document")
	}
	fresh := Block{Text: text, Markdown: true, ID: v.Next}
	if !reflect.DeepEqual(rows, fresh.Window(80, start, 24)) {
		t.Fatal("prepared window changed rendered or copied content")
	}
	transcript.Window(0, 0)
	if v.Blocks[0].cacheBytes() != 0 {
		t.Fatal("hidden document retained its parsing resources")
	}
}

func TestThinkingFoldPreservesFullHeightAndReflows(t *testing.T) {
	text := strings.Repeat("**한글** and a longer paragraph for wrapping.\n\n", 100)
	v := View{}
	v.AppendBlock(Block{Text: text, Details: text, Summary: "Thinking", Reasoning: true, Thinking: true, Markdown: true})
	block := &v.Blocks[0]
	full := block.Count(40)
	block.releaseParsed()
	v.SetThinkingCollapsed(true)
	if count := block.Count(40); count != 1 {
		t.Fatalf("folded rows = %d", count)
	}
	v.SetThinkingCollapsed(false)
	if !block.layout.ready || block.layout.key.text != text {
		t.Fatal("unfolding discarded the full-source height index")
	}
	if block.Count(40) != full || block.cacheBytes() != 0 {
		t.Fatal("restoring full height reparsed offscreen content")
	}
	fresh := Block{Text: text, Markdown: true, Thinking: true, ID: block.ID}
	if block.Count(20) != fresh.Count(20) {
		t.Fatal("resizing reused a stale full-source height")
	}
	if !reflect.DeepEqual(block.Window(20, 0, 8), fresh.Window(20, 0, 8)) {
		t.Fatal("unfolding changed visible content or copy ranges")
	}
}

func TestMeasuredHistorySharesOneDisplayBudget(t *testing.T) {
	text := strings.Repeat("**item** `value`\n\n", 1000)
	v := View{Follow: true}
	for range 100 {
		v.AppendBlock(Block{Text: text, Markdown: true})
	}
	var transcript Transcript
	transcript.Prepare(80, &v, nil)
	total := 0
	for i := range v.Blocks {
		total += v.Blocks[i].cacheBytes()
	}
	if total > displayCacheBudget {
		t.Fatalf("measured history retained %d bytes before choosing a window", total)
	}
	rows := transcript.Window(transcript.Count()-4, 4)
	found := false
	for _, row := range rows {
		found = found || row.ID == v.Next && strings.Contains(row.Text, "item")
	}
	if len(rows) != 4 || !found {
		t.Fatal("bounded measurements lost the newest visible source")
	}
	for i := 0; i < len(v.Blocks)-1; i++ {
		if v.Blocks[i].cacheBytes() != 0 || v.Blocks[i].Text != text {
			t.Fatal("hidden measurements retained parsed content or discarded source")
		}
	}
}
