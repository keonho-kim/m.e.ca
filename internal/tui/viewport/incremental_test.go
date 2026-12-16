// Purpose: Preserve transcript rows across folding, history eviction and resizing.
// Pattern: Differential behavior tests against independent complete layout.
// Usage: Viewport tests cover appends, bounded history, prepend, folding, live removal and reflow.
// Related: internal/tui/viewport/transcript_index.go, internal/tui/viewport/reference_test.go.
package viewport

import (
	"fmt"
	"reflect"
	"testing"
)

func TestIncrementalTranscriptMatchesFullLayout(t *testing.T) {
	view := View{Follow: true}
	var transcript Transcript
	live := Block{Markdown: true, Thinking: true}
	check := func(width int) {
		t.Helper()
		live.ID = view.Next + 1
		live.Text = fmt.Sprintf("**Thinking**\n\nstep %d", view.Next)
		transcript.Prepare(width, &view, []*Block{&live})
		start := max(0, transcript.Count()-12)
		got := transcript.Window(start, 12)
		var expected []Line
		for i := range view.Blocks {
			expected = AppendLines(expected, view.Blocks[i].Lines(width))
		}
		expected = AppendLines(expected, live.Lines(width))
		if transcript.Count() != len(expected) || !reflect.DeepEqual(got, expected[start:]) {
			t.Fatalf("width %d changed transcript rows after block %d", width, view.Next)
		}
	}
	view.Append("first", false)
	check(80)
	view.Prepend([]Block{{Text: "older\n\n\n"}})
	view.AppendBlock(Block{Summary: "summary", Details: "detail\nsecond\n"})
	check(20)
	view.ToggleDetails()
	check(20)
	for step := range 1000 {
		view.Append(fmt.Sprintf("message %d\n\n", step), false)
	}
	check(80)
	view.Append("latest", false)
	check(80)
	transcript.Prepare(80, &view, nil)
	transcript.Window(max(0, transcript.Count()-12), 12)
	view = View{Follow: true}
	view.Append("replacement history", false)
	transcript.Prepare(80, &view, nil)
	if got := transcript.Window(0, 12); len(got) != 1 || got[0].Text != "replacement history" {
		t.Fatal("replaced history reused old source references")
	}
}
