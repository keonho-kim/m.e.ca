// Purpose: Verify automatic reasoning folding preserves live text, originals and tool controls.
// Pattern: Terminal behavior tests over an isolated session.
// Usage: go test ./internal/tui/session -run TestThinkingAutoFold.
// Related: internal/tui/session/thinking_folding.go, internal/tui/session/chat_projection.go.
package session

import (
	"context"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func TestThinkingAutoFold(t *testing.T) {
	a := fixture(t)
	a.screen.SetSize(180, 32)
	a.work.state = workerAgent
	const thought = "Reasoning source that must remain available."
	a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: thought})
	a.keyEvent(tcell.NewEventKey(tcell.KeyCtrlG, "", 0))
	if keymapLabels(t, a)["Ctrl+G"] != "추론 자동 접기: 켜짐" {
		t.Fatal("Ctrl+G did not enable and advertise automatic thinking folding")
	}
	a.render()
	if !strings.Contains(strings.Join(screenRows(a, 32), "\n"), thought) || !a.work.state.agent() {
		t.Fatal("automatic folding hid ongoing reasoning or interrupted the request")
	}
	a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: thought, Text: "Visible answer"})
	a.render()
	screen := strings.Join(screenRows(a, 32), "\n")
	if strings.Contains(screen, thought) || !strings.Contains(screen, "추론 · 접힘") || !strings.Contains(screen, "Visible answer") {
		t.Fatal("reasoning did not fold when the answer started:", screen)
	}
	a.receiveRuntime(&runrecord.Event{Kind: "thinking", Thinking: thought})
	a.chat.output.AppendBlock(viewport.Block{Text: "Completion statistics", Thinking: true})
	a.chat.output.AppendBlock(viewport.Block{Summary: "Tool summary", Details: "Tool details"})
	a.keyEvent(tcell.NewEventKey(tcell.KeyCtrlO, "", tcell.ModCtrl|tcell.ModShift))
	if !a.chat.output.Collapsed {
		t.Fatal("Ctrl+Shift+O was confused with Ctrl+O")
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyCtrlO, "", 0))
	a.render()
	screen = strings.Join(screenRows(a, 32), "\n")
	if strings.Contains(screen, thought) || !strings.Contains(screen, "Completion statistics") || !strings.Contains(screen, "Tool details") {
		t.Fatal("reasoning and tool folding affected each other's content:", screen)
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyCtrlG, "", 0))
	a.render()
	screen = strings.Join(screenRows(a, 32), "\n")
	if !strings.Contains(screen, thought) || keymapLabels(t, a)["Ctrl+G"] != "추론 자동 접기: 꺼짐" || a.chat.output.Collapsed {
		t.Fatal("disabling automatic folding lost original reasoning or changed tool folding")
	}
}

func TestThinkingAutoFoldAtCompletionAndInterruption(t *testing.T) {
	for _, interrupted := range []bool{false, true} {
		a := screenFixture(t)
		a.chat.output.SetThinkingCollapsed(true)
		a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: thinkingMarkdown})
		if interrupted {
			a.work.state = workerAgentStopping
			a.receive(notice{Done: true, Err: context.Canceled})
		} else {
			a.receiveRuntime(&runrecord.Event{Kind: "thinking", Thinking: thinkingMarkdown})
		}
		block := a.chat.output.Blocks[0]
		if block.Text != "추론 · 접힘" || block.Details != thinkingMarkdown || a.chat.output.HasDetails() {
			t.Fatal("finished reasoning lost its original or became a tool result")
		}
		a.chat.output.SetThinkingCollapsed(false)
		checkThinkingMarkdown(t, a)
	}
}

func TestThinkingAutoFoldWaitsForAnswerContent(t *testing.T) {
	a := screenFixture(t)
	a.work.state = workerAgent
	a.chat.output.SetThinkingCollapsed(true)
	for _, prefix := range []string{"\n", "\n \t", "\n \t\u2003"} {
		a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: thinkingMarkdown, Text: prefix})
		checkThinkingMarkdown(t, a)
	}
	a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: thinkingMarkdown, Text: "\n\nAnswer"})
	a.render()
	shown := strings.Join(screenRows(a, 24), "\n")
	if !strings.Contains(shown, "추론 · 접힘") || !strings.Contains(shown, "Answer") {
		t.Fatal("meaningful answer content did not end the visible reasoning phase")
	}
	// A replacement snapshot can restart reasoning with no meaningful answer.
	a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: thinkingMarkdown, Text: "\u2003\n"})
	checkThinkingMarkdown(t, a)
	a.receiveRuntime(&runrecord.Event{Kind: "stream", Thinking: "\n\t", Text: "Answer"})
	a.render()
	if strings.Contains(strings.Join(screenRows(a, 24), "\n"), "추론 · 접힘") {
		t.Fatal("whitespace-only reasoning manufactured a folded section")
	}
}
