// Purpose: Preserve source, rendered rows and reading positions when live output becomes history.
// Pattern: Completion lifecycle contract tests.
// Usage: Viewport tests cover matching output, replacement and folded reasoning.
// Related: internal/tui/viewport/completion.go, internal/tui/session/chat_state.go.
package viewport

import (
	"reflect"
	"testing"
)

func TestLiveHandoffPreservesRowsAndCopySource(t *testing.T) {
	for _, folded := range []bool{false, true} {
		for _, changed := range []bool{false, true} {
			text := "## Heading\n\n- **한글** with 👩‍💻\n- second\n\n```go\nvar n = 1\n```"
			v := View{AutoCollapseThinking: folded}
			live := Block{Text: text, Markdown: true, Thinking: folded, ID: 20}
			var transcript Transcript
			transcript.Prepare(40, &v, []*Block{&live})
			transcript.Window(0, transcript.Count())
			parsed := &live.layout.parsed[0]
			if changed {
				text = "replacement **content**"
			}
			value := Block{Text: text, Markdown: true, SpaceAfter: 2}
			if folded {
				value = Block{Text: text, Details: text, Summary: "Thinking", Thinking: true, Reasoning: true, Markdown: true}
			}
			v.Complete(value, &live)
			if live.cacheBytes() != 0 || live.Text != "" {
				t.Fatal("handoff retained a second live owner")
			}
			block := &v.Blocks[0]
			if !changed && !folded && (len(block.layout.parsed) == 0 || &block.layout.parsed[0] != parsed) {
				t.Fatal("unchanged completion reparsed its visible Markdown")
			}
			transcript.Prepare(40, &v, nil)
			fresh := value
			fresh.ID = v.Next
			if folded {
				fresh.Text = value.Summary
			}
			if !reflect.DeepEqual(transcript.Window(0, transcript.Count()), fresh.Window(40, 0, fresh.Count(40))) {
				t.Fatal("completion changed content, spacing or source ranges")
			}
		}
	}
}
