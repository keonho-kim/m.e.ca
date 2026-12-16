// Purpose: Verify the terminal and browser expose the correct commands and dispatch each selection.
// Pattern: Public command and ranked search contracts.
// Usage: go test ./internal/commands -run TestCommand.
// Related: internal/commands/catalog.go, internal/commands/browser.go, internal/commands/parse.go.
package commands

import (
	"slices"
	"testing"
)

func describeCommand(description string) string { return description }

func TestCommandCatalog(t *testing.T) {
	supported := map[string]Kind{
		"!mcp": MCP, "!model": Model, "!language": Language, "!dir": Directory, "!new": NewSession,
		"!quit": Exit, "!team": Team, "!swarm": Swarm, "!config": Config, "!skills": Skills, "!compact": Compact,
	}
	terminal := Suggestions("!", describeCommand)
	browser := BrowserCatalog()
	var visible []Suggestion
	for _, suggestion := range terminal {
		name := suggestion.Name
		command, err := Parse(name)
		want, ok := supported[name]
		if !ok || err != nil || command.Kind != want || command.Argument != "" || suggestion.Description == "" {
			t.Fatalf("invalid or duplicate command %q: %+v, %v", name, command, err)
		}
		delete(supported, name)
		action, argument, err := BrowserInput(" " + name + " ")
		if want == NewSession || want == Exit {
			if err == nil {
				t.Errorf("browser accepted terminal command %q", name)
			}
			continue
		}
		if err != nil || action != name[1:] || argument != "" {
			t.Errorf("browser command %q: %q %q %v", name, action, argument, err)
		}
		visible = append(visible, suggestion)
	}
	if len(supported) != 0 {
		t.Errorf("missing commands: %v", supported)
	}
	if !slices.Equal(browser, visible) {
		t.Errorf("browser catalog: %v, want %v", browser, visible)
	}
}

func TestCommandSearch(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"!mo", []string{"!model", "!team"}},
		{"!odel", []string{"!model"}},
		{"!model", []string{"!model"}},
		{"!thinking", []string{"!model"}},
		{"!lang", []string{"!language"}},
		{"!interface", []string{"!language"}},
		{"!new", []string{"!new"}},
		{"!d", []string{"!dir", "!model", "!team", "!swarm", "!config", "!skills"}},
		{"!mdl", []string{"!model"}},
		{"!lng", []string{"!language"}},
		{"!qt", []string{"!quit"}},
		{"!unknown", nil},
		{"model", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			var names []string
			for _, match := range Suggestions(tc.query, describeCommand) {
				names = append(names, match.Name)
			}
			if !slices.Equal(names, tc.want) {
				t.Errorf("got %v, want %v", names, tc.want)
			}
		})
	}
}
