// Purpose: Own conversation presentation, visible history and runtime text independently of session I/O.
// Pattern: Event-loop-owned feature state.
// Usage: Session routes worker notices; chatState applies transcript changes and token measurements.
// Related: internal/tui/session/runtime_events.go, internal/tui/session/chat_projection.go, internal/tui/session/tokens.go.
package session

import (
	"strings"
	"time"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/usage"
	"github.com/keonho-kim/meca/internal/tui/transcript"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

type chatState struct {
	retry                           retryNotice
	details                         detailRead
	original                        *originalDocument
	toolActivity                    toolActivity
	chatVisible, selectedTranscript []viewport.Line
	historyLoading, historyEnd      bool
	chatProjection                  chatProjection
	meter                           *usage.Request
	measurements                    runrecord.Statistics
	refreshAfter                    time.Time
	tokenTotal                      modelapi.TokenUsage
	runSummary                      *viewport.Block
	output                          viewport.View
	stream, thinking                string
	hasThinking                     bool
	historyCursor                   int64
	historyRevision                 int
}

func (c *chatState) receiveTranscript(e *runrecord.Event, formatter transcript.Formatter) {
	if e.Statistics != nil {
		blocks := formatter.Event(*e)
		c.runSummary = &blocks[0]
		return
	}
	switch e.Kind {
	case "progress":
		c.output.Complete(transcript.Answer(e.Text), &c.chatProjection.stream)
		c.setStream("", "")
	case "thinking":
		c.output.Complete(formatter.Thought(e.Thinking), &c.chatProjection.thinking)
		c.setStream(c.stream, "")
	case "stream":
		c.setStream(e.Text, e.Thinking)
	case "response":
		c.complete(e.Thinking, e.Text, formatter)
	default:
		c.output.Append(e.Text, false)
	}
}

func (c *chatState) setStream(text, thinking string) {
	if c.thinking != thinking {
		c.hasThinking = strings.TrimSpace(thinking) != ""
	}
	c.stream, c.thinking = text, thinking
}

func (c *chatState) complete(thinking, text string, formatter transcript.Formatter) {
	c.output.Complete(formatter.Thought(thinking), &c.chatProjection.thinking)
	c.output.Complete(transcript.Answer(text), &c.chatProjection.stream)
	c.setStream("", "")
}
