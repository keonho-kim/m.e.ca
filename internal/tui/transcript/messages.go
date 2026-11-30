// Purpose: Project conversation messages and Thinking into styled, spaced terminal blocks.
// Pattern: Presentation projection.
// Usage: Session history and live output supply values and a redactor.
// Related: internal/tui/transcript/events.go, internal/agent/model/model.go, internal/tui/viewport/viewport.go.
package transcript

import (
	"strings"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/tui/locale"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

type Formatter struct {
	Language         locale.Language
	Redact           func(string) string
	RedactionVersion func() int
}

func (f Formatter) Message(m modelapi.Message) []viewport.Block {
	if m.ID == "team-report" {
		return nil
	}
	if m.ID == "team-user" {
		return []viewport.Block{{Text: "> " + f.Redact(m.Content) + "\n\n"}}
	}
	if m.Role == "user" {
		return []viewport.Block{{Text: f.User(f.Redact(m.Content))}}
	}
	if m.Role == "assistant" && m.Content != "" {
		return []viewport.Block{Answer(f.Redact(m.Content))}
	}
	return nil
}

func (f Formatter) User(text string) string { return "> " + text + "\n\n" + f.Language.Text("Agent") }
func Answer(text string) viewport.Block {
	return viewport.Block{Text: text, Markdown: true, SpaceAfter: 2}
}

// Thought keeps the original reasoning alongside its localized folded presentation.
func (f Formatter) Thought(text string) viewport.Block {
	if strings.TrimSpace(text) == "" {
		return viewport.Block{}
	}
	return viewport.Block{Text: text, Details: text, Summary: f.Language.Text("Thinking · collapsed"), Markdown: true, Thinking: true, Reasoning: true}
}
