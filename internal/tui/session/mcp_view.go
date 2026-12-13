// Purpose: Project MCP menus and exact JSON replies onto the visible terminal rows.
// Pattern: Filtered index and sparse preview window.
// Usage: The settings worker builds previews and the event loop projects visible rows.
// Related: internal/tui/session/mcp.go, internal/tui/session/mcp_form.go, internal/tui/view/preview.go.
package session

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/keonho-kim/meca/internal/mcp"
	"github.com/keonho-kim/meca/internal/tui/view"
)

// Format small replies without decoding numbers. Keep large or deeply
// nested replies compact and build the sparse line index off the event loop.
func mcpPreview(ctx context.Context, data []byte, width int) (*view.Preview, error) {
	if len(data) <= 16<<10 && bytes.Count(data, []byte("{"))+bytes.Count(data, []byte("[")) <= 128 {
		var buf bytes.Buffer
		if err := json.Indent(&buf, data, "", "  "); err != nil {
			return nil, err
		}
		data = buf.Bytes()
	}
	return view.BuildPreview(ctx, string(data), max(1, width-1), false)
}

func (m *mcpScreen) serverCount() int {
	if m.query == "" {
		return len(m.servers)
	}
	if m.filtered == nil || m.filter != m.query {
		m.filter = m.query
		needle := strings.ToLower(m.query)
		m.filtered = make([]int, 0, len(m.servers))
		for i, s := range m.servers {
			if strings.Contains(strings.ToLower(s.Name), needle) {
				m.filtered = append(m.filtered, i)
			}
		}
	}
	return len(m.filtered)
}

func (m *mcpScreen) serverAt(i int) mcp.Server {
	if m.query != "" {
		i = m.filtered[i]
	}
	return m.servers[i]
}

func (a *app) mcpCount() int {
	switch a.mcp.level {
	case "servers":
		return 1 + a.mcp.serverCount()
	case "registry":
		return len(a.mcp.results)
	case "output":
		return a.mcp.output.Count()
	}
	return len(a.mcpRows())
}

func (a *app) mcpWindow(h int) ([]string, int) {
	m := &a.mcp
	if m.level != "servers" && m.level != "registry" && m.level != "output" {
		rows := a.mcpRows()
		return rows, min(len(rows)-1, m.rows[m.level])
	}
	count := a.mcpCount()
	if count == 0 {
		return []string{"—"}, 0
	}
	i := min(count-1, m.rows[m.level])
	m.rows[m.level] = i
	visible := max(1, h-4)
	start := max(0, i-visible+1)
	end := min(count, start+visible)
	rows := make([]string, 0, end-start)
	if m.level == "output" {
		for _, line := range m.output.Window(start, end-start) {
			rows = append(rows, line.Text)
		}
	} else {
		for j := start; j < end; j++ {
			switch {
			case m.level == "registry":
				s := m.results[j]
				rows = append(rows, s.Name+"  "+s.Target)
			case j == 0:
				rows = append(rows, a.language.Text("Search")+"  "+m.query)
			default:
				s := m.serverAt(j - 1)
				rows = append(rows, s.Name+"   "+s.Scope+"   "+s.Transport+"   "+s.Status+" ›")
			}
		}
	}
	return rows, i - start
}

func (a *app) renderMCP(w, h int) {
	m := &a.mcp
	rows, i := a.mcpWindow(h)
	if m.editing {
		value := m.editor.String()
		if m.level == "form" && i == 5 {
			value = strings.Repeat("•", min(m.editor.Len(), 32))
		}
		rows[i] = "› " + value
	}
	a.headerTitle = "MCP / " + m.level
	if m.level == "detail" || m.level == "output" {
		a.headerTitle += " / " + m.server.Name
	}
	status := m.message
	if status == "" {
		status = "↑ ↓   → Enter   ← Esc    PgUp PgDn"
	}
	view.Menu(a.screen, view.MenuDisplay{Title: a.headerTitle, Selected: i, Choices: rows, Status: status, Usage: a.chat.displayTokens(), Activity: a.activity()}, w, h)
}
