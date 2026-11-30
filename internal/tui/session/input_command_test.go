// Purpose: Keep command hints consistent with edited, restored and context-dependent drafts.
// Pattern: Composer classification contract tests.
// Usage: Session tests compare preview routing with actual submission parsing.
// Related: internal/tui/session/input_command.go, internal/tui/input/editor.go.
package session

import (
	"testing"

	"github.com/keonho-kim/meca/internal/agent/media"
	"github.com/keonho-kim/meca/internal/commands"
)

func TestInputPreviewTracksDraftAndContext(t *testing.T) {
	a := screenFixture(t)
	check := func(want commands.Kind, valid bool) {
		t.Helper()
		kind, ok := a.previewInput()
		command, err := a.inputCommand()
		if kind != want || ok != valid || (err == nil) != valid || valid && command.Kind != kind {
			t.Fatalf("preview=%v/%v submit=%+v/%v want=%v/%v", kind, ok, command, err, want, valid)
		}
	}
	a.compose.editor.Set(":q")
	check(commands.Quit, true)
	draft := a.compose.editor
	a.compose.editor.Set("temporary")
	check(commands.Message, true)
	last := a.compose.editor.Revision()
	a.compose.editor.Restore(draft)
	if a.compose.editor.Revision() <= last {
		t.Fatal("restoring a queued draft reused an observed revision")
	}
	a.compose.editor.Set("!model")
	check(commands.Model, true)
	a.compose.editor.Set(":q")
	check(commands.Quit, true)
	a.page, a.files.browser.Input = "files", true
	check(commands.Message, true)
	command, _ := a.inputCommand()
	if command.Argument != ":q" {
		t.Fatal("file composer lost the literal quit text")
	}
	a.compose.editor.Set("")
	check(commands.Empty, true)
	a.compose.images = []media.Image{{}}
	check(commands.Message, true)
	a.compose.images = nil
	check(commands.Empty, true)
	a.compose.editor.Set("bad\x00input")
	check(commands.Empty, false)
	a.compose.editor.Set("한글 request")
	check(commands.Message, true)
}
