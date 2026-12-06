// Purpose: Verify translated primary and supporting hints occupy consistent footer rows.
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
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func TestKeymapLayoutPrimaryAndSupportingRows(t *testing.T) {
	for _, lang := range []locale.Language{locale.Korean, locale.English} {
		a := screenFixture(t)
		a.language = lang
		a.screen.SetSize(120, 24)
		a.work.state = workerAgent
		a.chat.output.AppendBlock(viewport.Block{Summary: "summary", Details: "details"})
		a.render()
		if a.footerRows != 3 {
			t.Fatalf("expected two keymap rows, got %d footer rows", a.footerRows)
		}
		primary := screenLine(a.screen, 22, 120)
		supporting := screenLine(a.screen, 23, 120)
		for _, key := range []string{"Ctrl+C", "Esc", "Enter", "Tab", "!"} {
			if !strings.Contains(primary, key) {
				t.Fatalf("primary hint %q misplaced: %q", key, primary)
			}
		}
		for _, label := range []string{"Newline", "Input history", "Auto-fold thinking: OFF", "Expand tools", "Scroll"} {
			if !strings.Contains(supporting, lang.Text(label)) {
				t.Fatalf("supporting hint %q misplaced: %q", lang.Text(label), supporting)
			}
		}
	}
}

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
