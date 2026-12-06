// Purpose: Verify eight interface choices, localized formatting and literal preservation.
// Pattern: Public terminal presentation contracts.
// Usage: go test ./internal/tui/locale -run 'TestInterfaceLanguages|TestLocalizedFormatting'.
// Related: internal/tui/locale/locale.go, internal/tui/locale/preference.go.
package locale

import (
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/commands"
	"github.com/keonho-kim/meca/internal/config"
)

func TestInterfaceLanguages(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	for _, tc := range []struct{ preference, label string }{
		{"en", "Interface language"}, {"ko", "언어 설정"}, {"zh-CN", "界面语言"},
		{"ja", "表示言語"}, {"fr", "Langue de l’interface"}, {"de", "Sprache der Oberfläche"},
		{"es", "Idioma de la interfaz"}, {"pt-BR", "Idioma da interface"},
	} {
		lang := Resolve(t.Context(), config.Language(tc.preference))
		if got := lang.Text("Interface language"); got != tc.label {
			t.Errorf("%s: got %q want %q", tc.preference, got, tc.label)
		}
	}
	if got := English.Text("추론"); got != "추론" {
		t.Fatalf("a non-key literal was translated: %q", got)
	}
}

func TestCommandNamesAreLanguageIndependent(t *testing.T) {
	canonical := commands.Suggestions("!", English.Text)
	for _, choice := range Choices() {
		if choice.Value == config.LanguageAuto {
			continue
		}
		lang := Resolve(t.Context(), choice.Value)
		actual := commands.Suggestions("!", lang.Text)
		if len(actual) != len(canonical) {
			t.Fatalf("%s changed the available commands", choice.Value)
		}
		for index, entry := range actual {
			if entry.Name != canonical[index].Name {
				t.Fatalf("%s renamed %s to %s", choice.Value, canonical[index].Name, entry.Name)
			}
		}
	}
	for _, input := range []string{"!언어", "!语言", "!言語", "!langue", "!sprache", "!idioma"} {
		command, _ := commands.Parse(input)
		if command.Kind == commands.Language {
			t.Fatalf("localized command alias was accepted: %s", input)
		}
	}
}

func TestLocalizedFormatting(t *testing.T) {
	if got := English.Format("Created %d directories", 1); got != "Created 1 directory" {
		t.Fatal(got)
	}
	de := Resolve(t.Context(), config.LanguageGerman)
	if got := de.Format("%d", int64(9223372036854775807)); got != "9.223.372.036.854.775.807" {
		t.Fatal(got)
	}
	fr := Resolve(t.Context(), config.LanguageFrench)
	if got := fr.Format("Queued (%d)", 1234); !strings.Contains(got, "1\u00a0234") {
		t.Fatal(got)
	}
	if got := fr.Cost(new(0.012345)); got != "COÛT TOTAL $0,012345" {
		t.Fatal(got)
	}
}
