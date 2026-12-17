// Purpose: Verify settings commands stage changes and file navigation closes without stopping active work.
// Pattern: Virtual terminal command contract tests.
// Usage: go test ./internal/tui/session -run 'TestLanguageScreen|TestFileScreen'.
// Related: internal/tui/session/language.go, internal/tui/session/files.go, internal/tui/session/keys.go.
package session

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/fileview"
	"github.com/keonho-kim/meca/internal/tui/locale"
	"github.com/keonho-kim/meca/internal/tui/preview"
)

func TestLanguageScreenStagesAndConfirms(t *testing.T) {
	a := screenFixture(t)
	a.language = locale.English
	a.openLanguage()
	if labels := keymapLabels(t, a); labels["→"] != "Next value" || labels["←"] != "Previous value" || labels["↑/↓"] != "Select" {
		t.Fatal(labels)
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyLeft, "", 0))
	if a.choice != len(languageChoices)-1 {
		t.Fatal("left did not select the previous language")
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyRight, "", 0))
	a.keyEvent(tcell.NewEventKey(tcell.KeyDown, "", 0))
	a.keyEvent(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if a.page != "language" || a.opts.Config.Language != config.LanguageAuto || !strings.Contains(modelScreen(a), "Save current settings?") {
		t.Fatal("language changed before save confirmation")
	}
	if labels := keymapLabels(t, a); labels["Y"] != "Save" || labels["Shift+N"] != "Discard" || labels["Esc"] != "Keep editing" {
		t.Fatal(labels)
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if a.page != "language" || a.choice != 1 {
		t.Fatal("confirmation Esc lost the language draft")
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	a.keyEvent(tcell.NewEventKey(tcell.KeyRune, "n", 0))
	if a.page != "language" || !a.languageConfirm {
		t.Fatal("lowercase n dismissed confirmation")
	}
	a.keyEvent(tcell.NewEventKeyEx(tcell.KeyRune, "n", tcell.ModShift, true, tcell.KeyN, 1))
	if a.page != "chat" || a.opts.Config.Language != config.LanguageAuto || a.language != locale.English {
		t.Fatal("N applied the language draft")
	}
}

func TestFileScreenEscClosesForegroundBeforeActiveTask(t *testing.T) {
	a := screenFixture(t)
	a.page = "files"
	a.files.browser.Open(".", []fileview.Entry{{Name: "README.md"}}, false)
	a.files.browser.Input = true
	a.files.browser.Selected = map[string]bool{"README.md": true}
	a.compose.editor.Set("keep draft")
	a.files.filePreview = &preview.State{Full: true}
	a.work.state = workerAgent
	cancelled := false
	a.work.cancel = func() { cancelled = true }
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if a.files.filePreview != nil || a.page != "files" || !a.files.browser.Input || cancelled {
		t.Fatal("Esc did not close only the file preview")
	}
	if label := keymapLabels(t, a)["Esc"]; label != "닫기" {
		t.Fatalf("input Escape hint=%q", label)
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if a.page != "chat" || cancelled || a.compose.editor.String() != "keep draft" || !a.files.browser.Selected["README.md"] {
		t.Fatal("closing file browser cancelled active work or lost the draft")
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if !cancelled {
		t.Fatal("chat Escape no longer stops the active task")
	}
}

func TestFileScreenEscCancelsLookupAndCloses(t *testing.T) {
	a := screenFixture(t)
	a.page, a.files.directoryLoading = "files", true
	cancelled := false
	a.files.reads.Directory.Begin(0, func() { cancelled = true })
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if !cancelled || a.files.directoryLoading || a.page != "chat" {
		t.Fatal("Esc did not cancel lookup and return to chat in one step")
	}
}
