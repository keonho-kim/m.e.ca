// Purpose: Verify Thinking Markdown across streaming, completion, interruption and restoration.
// Pattern: Virtual terminal and temporary-history integration tests.
// Usage: go test ./internal/tui/session -run TestThinkingMarkdown.
// Related: internal/tui/session/chat_projection.go, internal/tui/session/runtime_events.go, internal/tui/transcript/events.go.
package session

import (
	"context"
	"strings"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

const thinkingMarkdown = "# Review\n\n- **inspect** `main.go`\n\n```text\n**literal code**\n```\n\n3~5, ~~keep~~ 😀"

func TestThinkingMarkdownStreaming(t *testing.T) {
	a := screenFixture(t)
	for _, source := range []string{"# Review", thinkingMarkdown} {
		a.receive(notice{Event: &runrecord.Event{Kind: "stream", Thinking: source}})
		a.render()
		if line := screenLine(a.screen, 1, 80); !strings.Contains(line, "Review") || strings.Contains(line, "# Review") {
			t.Fatalf("Thinking snapshot remained literal: %q", line)
		}
		if a.chat.thinking != source {
			t.Fatal("rendering changed the raw Thinking snapshot")
		}
	}
	checkThinkingMarkdown(t, a)
}

func TestThinkingMarkdownCompletionAndInterruption(t *testing.T) {
	for _, route := range []string{"thinking", "response", "interrupted"} {
		t.Run(route, func(t *testing.T) {
			a := screenFixture(t)
			if route == "interrupted" {
				a.work.state = workerAgentStopping
				a.receive(notice{Event: &runrecord.Event{Kind: "stream", Thinking: thinkingMarkdown}})
				a.receive(notice{Done: true, Err: context.Canceled})
			} else {
				a.receive(notice{Event: &runrecord.Event{Kind: route, Thinking: thinkingMarkdown}})
			}
			if len(a.chat.output.Blocks) != 1 || a.chat.output.Blocks[0].Text != thinkingMarkdown || !a.chat.output.Blocks[0].Thinking || !a.chat.output.Blocks[0].Markdown {
				t.Fatal("Thinking lost its raw source or Markdown presentation")
			}
			checkThinkingMarkdown(t, a)
		})
	}
}

func TestThinkingMarkdownHistory(t *testing.T) {
	a := fixture(t)
	if err := a.opts.Store.RecordEvent(a.ctx, a.opts.Session.ID, runrecord.Event{Kind: "thinking", Thinking: thinkingMarkdown}); err != nil {
		t.Fatal(err)
	}
	if err := a.loadHistory(); err != nil {
		t.Fatal(err)
	}
	if len(a.chat.output.Blocks) != 1 || a.chat.output.Blocks[0].Text != thinkingMarkdown || !a.chat.output.Blocks[0].Thinking || !a.chat.output.Blocks[0].Markdown {
		t.Fatal("history did not restore the original Thinking as Markdown")
	}
	checkThinkingMarkdown(t, a)
}

func checkThinkingMarkdown(t *testing.T, a *app) {
	t.Helper()
	a.render()
	var body strings.Builder
	for y := 1; y < a.inputRegion.y; y++ {
		body.WriteString(screenLine(a.screen, y, 80))
		body.WriteByte('\n')
	}
	for _, want := range []string{"Review", "• inspect main.go", "**literal code**", "3~5, ~~keep~~ 😀"} {
		if !strings.Contains(body.String(), want) {
			t.Fatalf("Thinking Markdown is missing %q: %s", want, body.String())
		}
	}
	if strings.Contains(body.String(), "# Review") || strings.Contains(body.String(), "`main.go`") {
		t.Fatal("Thinking markup was shown literally")
	}
}
