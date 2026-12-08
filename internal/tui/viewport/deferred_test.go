// Purpose: Verify folded originals defer cold offscreen work without losing source or reading identity.
// Pattern: Presentation admission and asynchronous preparation contracts.
// Usage: go test ./internal/tui/viewport -run TestDeferred.
// Related: internal/tui/viewport/details.go, internal/tui/viewport/transcript_index.go.
package viewport

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDeferredFoldFrameLeavesOffscreenOriginalsCold(t *testing.T) {
	for _, reasoning := range []bool{false, true} {
		view := View{Follow: true, Collapsed: !reasoning, AutoCollapseThinking: reasoning}
		text := strings.Repeat("A **styled** paragraph with `code`.\n\n", 4096)
		for range 32 {
			view.AppendBlock(Block{Summary: "summary", Details: text, Markdown: true, Thinking: reasoning, Reasoning: reasoning})
		}
		var transcript Transcript
		transcript.Prepare(80, &view, nil)
		transcript.Window(transcript.Start(&view, 24), 24)
		if reasoning {
			view.SetThinkingCollapsed(false)
		} else {
			view.ToggleDetails()
		}
		transcript.Prepare(80, &view, nil)
		transcript.Window(transcript.Start(&view, 24), 24)
		for i := 0; i < len(view.Blocks)-1; i++ {
			if len(view.Blocks[i].layout.points) > 0 {
				t.Fatal("expansion synchronously indexed an offscreen original")
			}
			if view.Blocks[i].Details != text {
				t.Fatal("deferred expansion discarded its original")
			}
		}
		request := transcript.PendingLayout()
		if request == nil {
			t.Fatal("visible original did not request preparation")
		}
		prepared, err := request.Prepare(t.Context())
		if err != nil || !transcript.ApplyLayout(prepared) {
			t.Fatal("matching preparation was not applied", err)
		}
		transcript.Prepare(80, &view, nil)
		rows := transcript.Window(transcript.Start(&view, 24), 24)
		fresh := Block{Text: text, Markdown: true, Thinking: reasoning, ID: view.Next}
		want := fresh.Window(80, fresh.Count(80)-24, 24)
		if len(rows) != len(want) {
			t.Fatal("prepared window changed its row count")
		}
		for i, row := range rows {
			if row.Text != want[i].Text || row.Row != want[i].Row || row.ID != want[i].ID || row.Thinking != want[i].Thinking {
				t.Fatalf("prepared window changed row %d: %+v", i, row)
			}
		}
	}
}

func TestDeferredResultRejectsChangedSourceWidthAndFold(t *testing.T) {
	for _, changed := range []string{"source", "width", "fold"} {
		t.Run(changed, func(t *testing.T) {
			view := View{Follow: true}
			text := strings.Repeat("**원문** 👩‍💻\n\n", 2048)
			view.AppendBlock(Block{Summary: "summary", Details: text, Markdown: true})
			var transcript Transcript
			transcript.Prepare(80, &view, nil)
			transcript.Window(transcript.Start(&view, 8), 8)
			request := transcript.PendingLayout()
			if request == nil {
				t.Fatal("missing cold preparation")
			}
			prepared, err := request.Prepare(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			switch changed {
			case "source":
				view.Update(view.Next, Block{Summary: "summary", Details: text + "changed", Markdown: true})
			case "width":
				transcript.Prepare(20, &view, nil)
			case "fold":
				view.ToggleDetails()
			}
			if transcript.ApplyLayout(prepared) {
				t.Fatal("obsolete preparation changed the display")
			}
		})
	}
}

func TestDeferredCanceledPreparation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := (LayoutRequest{}).Prepare(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("canceled calculation was accepted", err)
	}
}

func TestDeferredFailureDoesNotRetryUntilPresentationChanges(t *testing.T) {
	view := View{Follow: true}
	view.AppendBlock(Block{Summary: "summary", Details: strings.Repeat("original\n", 4096)})
	var transcript Transcript
	transcript.Prepare(80, &view, nil)
	transcript.Window(transcript.Start(&view, 8), 8)
	request := transcript.PendingLayout()
	if request == nil || !transcript.FailLayout(*request, "display unavailable") {
		t.Fatal("could not report preparation failure")
	}
	transcript.Prepare(80, &view, nil)
	rows := transcript.Window(transcript.Start(&view, 8), 8)
	if rows[0].Text != "display unavailable" || transcript.PendingLayout() != nil {
		t.Fatal("failed preparation retried or lost its visible error")
	}
	view.ToggleDetails()
	view.ToggleDetails()
	transcript.Prepare(80, &view, nil)
	transcript.Window(transcript.Start(&view, 8), 8)
	if transcript.PendingLayout() == nil {
		t.Fatal("a fresh expansion could not retry")
	}
}
