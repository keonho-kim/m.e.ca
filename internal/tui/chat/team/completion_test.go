// Purpose: Verify team speech layout across completion and reflow.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tui/chat/team.
// Related: internal/tui/chat/team/events.go, internal/tui/transcript/team.go, internal/tui/chat/team/message.go.
package team

import (
	"strings"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func TestTeamCompletionKeepsOwnPairAndMatchesSavedSpeech(t *testing.T) {
	f := formatter()
	f.Redact = func(text string) string { return strings.ReplaceAll(text, "secret", "[hidden]") }
	var state State
	output := viewport.View{Follow: true}
	state.Apply(runrecord.Event{Kind: "stream", Agent: "Hana", Text: "draft"}, f, &output)
	owned := state.peers["Hana"].message
	event := runrecord.Event{Kind: "team_progress", Agent: "Hana", Text: "**result** secret", Final: true}
	state.Apply(event, f, &output)
	saved := f.Event(event)
	if len(output.Blocks) != 2 || len(saved) != 2 || output.Blocks[0].ID != owned.header || output.Blocks[1].ID != owned.body {
		t.Fatal("completion duplicated the existing response or lost its source identity")
	}
	for i, block := range output.Blocks {
		if block.Text != saved[i].Text || block.SpaceAfter != saved[i].SpaceAfter || strings.Contains(block.Text, "secret") {
			t.Fatalf("live and saved public speech differ: %+v", block)
		}
	}
	if output.Blocks[1].Streaming || state.peers["Hana"].message != (messageDisplay{}) {
		t.Fatal("completed speech retained active stream ownership")
	}
}

func TestSpeechSpacingSurvivesStreamingCompletionAndReflow(t *testing.T) {
	var state State
	output := viewport.View{Follow: true}
	for _, event := range []runrecord.Event{
		{Kind: "stream", Agent: "Hana", Text: "A"},
		{Kind: "stream", Agent: "Ren", Text: "B-public"},
		{Kind: "stream", Agent: "Hana", Text: "A-public\n\n\n\n"},
		{Kind: "team_progress", Agent: "Hana", Text: "A-public"},
		{Kind: "team_progress", Agent: "Ren", Text: "B-public\n"},
	} {
		state.Apply(event, formatter(), &output)
		if len(output.Blocks) != 4 {
			continue
		}
		for _, width := range []int{12, 80} {
			var layout viewport.Transcript
			layout.Prepare(width, &output, nil)
			rows := layout.Window(0, layout.Count())
			if len(rows) != 10 || rows[0].Text != "Hana" || rows[5].Text != "Ren" {
				t.Fatalf("%s width %d: spacing changed: %+v", event.Kind, width, rows)
			}
			for _, row := range []int{1, 3, 4, 6, 8, 9} {
				if rows[row].Text != "" {
					t.Fatalf("%s width %d: row %d is not blank: %q", event.Kind, width, row, rows[row].Text)
				}
			}
			if rows[7].Text != "B-public" {
				t.Fatalf("Ren's body lost attribution: %+v", rows)
			}
		}
	}
}
