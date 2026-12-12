// Purpose: Verify contextual shortcuts for field editing and file previews.
// Pattern: Virtual terminal layout contract tests.
// Usage: go test ./internal/tui/session -run TestKeymapLayout.
// Related: internal/tui/session/keymap.go, internal/tui/view/keymap.go, internal/tui/locale/messages/en/controls.json.
package session

import (
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/tui/locale"
	"github.com/keonho-kim/meca/internal/tui/preview"
	modelsettings "github.com/keonho-kim/meca/internal/tui/settings/model"
)

func TestKeymapLayoutClearAndPreviewLabels(t *testing.T) {
	for _, lang := range []locale.Language{locale.Korean, locale.English} {
		a := screenFixture(t)
		a.language = lang
		a.openModel()
		a.connection.modelForm.Row, a.connection.modelForm.Editing = modelsettings.Endpoint, true
		a.screen.SetSize(64, 24)
		a.render()
		if keys := footerKeyText(a); !strings.Contains(keys, lang.Text("Clear field")) || strings.Contains(keys, "←/→") {
			t.Fatalf("field hints are ambiguous or redundant: %q", keys)
		}
		a.page = "files"
		a.files.filePreview = &preview.State{Full: true}
		if labels := keymapLabels(t, a); labels["Tab"] != lang.Text("Split preview") {
			t.Fatal(labels)
		}
		a.files.filePreview.Full = false
		if labels := keymapLabels(t, a); labels["Enter"] != lang.Text("Fullscreen") {
			t.Fatal(labels)
		}
	}
}
