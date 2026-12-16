// Purpose: Keep hidden tool details collapsed when the same result arrives again.
// Pattern: Presentation transition regression tests.
// Usage: go test ./internal/tui/viewport -run TestUnchangedCollapsedDetail.
// Related: internal/tui/viewport/update.go, internal/tui/viewport/details.go, internal/tui/viewport/window.go.
package viewport

import (
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestUnchangedCollapsedDetailStaysHidden(t *testing.T) {
	value := Block{Text: "full result", Summary: "brief", Details: "full result", DetailRef: &runrecord.EventReference{Session: "original", Sequence: 1}}
	view := View{Follow: true, Collapsed: true}
	view.AppendBlock(value)
	var layout Transcript
	layout.Prepare(80, &view, nil)
	layout.Window(0, layout.Count())
	if !view.Update(view.Next, value) {
		t.Fatal("collapsed result update failed")
	}
	if view.Blocks[0].Text != "brief" || view.Blocks[0].Details != "" {
		t.Fatal("no-op detection restored hidden details")
	}
}
