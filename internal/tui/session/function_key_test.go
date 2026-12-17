// Purpose: Return from shortcut help without losing the focused screen or active task.
// Pattern: Virtual terminal regression tests.
// Usage: go test ./internal/tui/session -run TestShortcutHelpReturnsToFocus.
// Related: internal/tui/session/keys.go, internal/tui/session/render.go, internal/tui/view/footer.go.
package session

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestShortcutHelpReturnsToFocus(t *testing.T) {
	for _, width := range []int{32, 160} {
		for _, page := range []string{"chat", "model"} {
			t.Run(fmt.Sprintf("width=%d/page=%s", width, page), func(t *testing.T) {
				a := screenFixture(t)
				a.screen.SetSize(width, 24)
				if page == "model" {
					a.openModel()
				} else {
					a.page = page
				}
				a.compose.editor.Set("keep draft")
				a.menuInput.Set("keep field")
				a.chat.output.Append("existing conversation", false)
				a.work.state = workerAgent
				cancelled := false
				a.work.cancel = func() { cancelled = true }
				a.render()
				before := strings.Join(screenRows(a, 24), "\n")
				a.keyEvent(tcell.NewEventKey(tcell.KeyF1, "", 0))
				a.render()
				if a.page != page || a.compose.editor.String() != "keep draft" || a.menuInput.String() != "keep field" || cancelled || !a.work.state.active() {
					t.Fatal("help changed focus, input or running task")
				}
				a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
				a.render()
				if after := strings.Join(screenRows(a, 24), "\n"); after != before {
					t.Fatal("help did not restore the screen")
				}
				if page == "chat" {
					a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
					if !cancelled {
						t.Fatal("help intercepted normal task cancellation")
					}
				}
			})
		}
	}
}
