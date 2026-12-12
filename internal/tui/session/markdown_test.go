// Purpose: Verify live and restored agent Markdown renders while tool and user text stays literal.
// Pattern: Simulated terminal workflow tests.
// Usage: go test ./internal/tui/session -run TestMarkdown.
// Related: internal/tui/session/runtime_events.go, internal/tui/session/render_chat.go.
package session

import (
	"strings"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/tui/transcript"
)

func TestMarkdownLiveAndRestored(t *testing.T) {
	a := screenFixture(t)
	a.receive(notice{Event: &runrecord.Event{Kind: "stream", Text: "# Heading\n\n**strong** 😀"}})
	a.render()
	first := screenLine(a.screen, 1, 80)
	if !strings.Contains(first, "Heading") || strings.Contains(first, "# Heading") {
		t.Fatalf("stream not rendered: %q", first)
	}
	a.receive(notice{Event: &runrecord.Event{Kind: "response", Text: "# Heading\n\n**strong** 😀"}})
	formatter := transcript.Formatter{Redact: func(s string) string { return s }}
	saved := formatter.Message(modelapi.Message{Role: "assistant", Content: "# Heading\n\n**strong** 😀"})
	if len(saved) != 1 || !saved[0].Markdown || !a.chat.output.Blocks[0].Markdown {
		t.Fatal("live and restored markup mismatch")
	}
}
func TestMarkdownUserRemainsLiteral(t *testing.T) {
	formatter := transcript.Formatter{Redact: func(s string) string { return s }}
	block := formatter.Message(modelapi.Message{Role: "user", Content: "**literal**"})[0]
	if block.Markdown || !strings.Contains(block.Text, "**literal**") {
		t.Fatal("user text interpreted as agent Markdown")
	}
}

func TestMarkdownToolOutputRemainsLiteral(t *testing.T) {
	a := screenFixture(t)
	a.receive(notice{Event: &runrecord.Event{Kind: "tool_succeeded", Call: &toolapi.Call{ID: "read", Name: "execute_command", Arguments: []byte(`{"command":"cat a"}`)}, Text: "**literal tool output**"}})
	if len(a.chat.output.Blocks) != 1 || a.chat.output.Blocks[0].Markdown || !strings.Contains(a.chat.output.Blocks[0].Text, "**literal tool output**") {
		t.Fatal("tool output was interpreted as Markdown")
	}
}
