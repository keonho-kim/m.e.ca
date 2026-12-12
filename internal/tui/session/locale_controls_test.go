// Purpose: Verify localized settings show the available Thinking choices.
// Pattern: Bilingual virtual terminal test.
// Usage: go test ./internal/tui/session -run TestLocalizedThinking.
// Related: internal/tui/session/render_model.go, internal/tui/view/settings.go.
package session

import (
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/tui/locale"
	modelsettings "github.com/keonho-kim/meca/internal/tui/settings/model"
)

func TestLocalizedThinkingChoices(t *testing.T) {
	for _, lang := range []locale.Language{locale.Korean, locale.English} {
		a := screenFixture(t)
		a.language = lang
		conn, err := connection.New(connection.VLLM, "")
		if err != nil {
			t.Fatal(err)
		}
		on := true
		a.connection.selection = connection.Selection{Connection: conn, Model: "alias", Thinking: &on, ThinkingSupported: true}
		a.openModel()
		a.render()
		y := 2 + modelsettings.Thinking
		shown := screenLine(a.screen, y, 80)
		if !strings.Contains(shown, lang.Text("thinking")) || !strings.Contains(shown, "ON / OFF") || strings.Contains(shown, "DEFAULT") {
			t.Fatal(shown)
		}
	}
}
