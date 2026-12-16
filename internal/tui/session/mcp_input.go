// Purpose: Route server-requested information to an isolated editor outside the chat draft.
// Pattern: Transient input overlay on the terminal event loop.
// Usage: MCP changes post a wake-up, then the UI reads only pending questions.
// Related: internal/mcp/interaction.go, internal/tui/session/events.go.
package session

import (
	"encoding/json"
	"strings"

	"github.com/gdamore/tcell/v3"

	"github.com/keonho-kim/meca/internal/mcp"
	"github.com/keonho-kim/meca/internal/tui/input"
	"github.com/keonho-kim/meca/internal/tui/view"
)

type mcpPrompt struct {
	ID, Server, Kind, Session string
	Payload                   json.RawMessage
	editor                    input.Editor
	errorText                 string
	scroll                    int
}

func (a *app) refreshMCPInput() {
	raw, err := a.opts.MCP.Run(a.ctx, mcp.Request{Action: "pending"})
	var items []mcpPrompt
	if err != nil || json.Unmarshal(raw, &items) != nil || len(items) == 0 {
		a.question = nil
		return
	}
	for i := range items {
		if a.question != nil && items[i].ID == a.question.ID {
			return
		}
	}
	a.question = &items[0]
}

func (a *app) inputMCPKey(e *tcell.EventKey) {
	q := a.question
	switch e.Key() {
	case tcell.KeyPgUp:
		q.scroll = max(0, q.scroll-1)
		return
	case tcell.KeyPgDn:
		q.scroll++
		return
	case tcell.KeyEscape, tcell.KeyEnter:
	default:
		input.EditKey(&q.editor, e)
		return
	}
	action := "accept"
	var content any
	if e.Key() == tcell.KeyEscape {
		action = "cancel"
	} else if q.Kind == "oauth" {
		content = q.editor.String()
	} else if q.editor.String() != "" {
		if json.Unmarshal([]byte(q.editor.String()), &content) != nil {
			q.errorText = "Invalid JSON"
			return
		}
	} else {
		content = map[string]any{}
	}
	body, _ := json.Marshal(map[string]any{"id": q.ID, "action": action, "content": content})
	_, err := a.opts.MCP.Run(a.ctx, mcp.Request{Action: "respond", Params: body})
	if err != nil {
		q.errorText = "Invalid response"
	}
	a.refreshMCPInput()
}

func (a *app) renderMCPInput(w, h int) {
	q := a.question
	body := []rune(string(q.Payload))
	var lines []string
	for len(body) > 0 {
		n := min(len(body), max(1, w/2))
		lines = append(lines, string(body[:n]))
		body = body[n:]
	}
	visible := max(1, h-6)
	q.scroll = min(q.scroll, max(0, len(lines)-visible))
	for i, line := range lines[q.scroll:min(len(lines), q.scroll+visible)] {
		view.Text(a.screen, 0, 2+i, w, line, tcell.StyleDefault)
	}
	value := q.editor.String()
	if q.Kind == "oauth" {
		value = strings.Repeat("•", min(w/2, q.editor.Len()))
	}
	view.Text(a.screen, 0, 0, w, "MCP · "+q.Server+" · "+q.Kind+" "+q.Session, tcell.StyleDefault)
	view.Text(a.screen, 0, max(0, h-3), w, "> "+value, tcell.StyleDefault)
	view.Text(a.screen, 0, max(0, h-2), w, "Enter  ·  Esc  ·  PgUp/PgDn   "+q.errorText, tcell.StyleDefault)
}
