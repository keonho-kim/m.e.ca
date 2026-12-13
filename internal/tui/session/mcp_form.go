// Purpose: Present editable server fields and explicit discovery operations.
// Pattern: Menu and form transitions.
// Usage: MCP keyboard navigation edits one field at a time.
// Related: internal/tui/session/mcp.go, internal/mcp/config.go.
package session

import (
	"encoding/json"
	"fmt"

	"github.com/keonho-kim/meca/internal/mcp"
)

var mcpMethods = mcp.InspectorMethods()

func (a *app) mcpRows() []string {
	m := &a.mcp
	t := a.language.Text
	s := m.server
	switch m.level {
	case "root":
		return []string{t("Add MCP server") + " ›", fmt.Sprintf("%s (%d) ›", t("MCP servers"), len(m.servers))}
	case "add":
		return []string{"STDIO ›", "Streamable HTTP ›", t("Search registry") + " ›", t("Import JSON") + " ›"}
	case "detail":
		enable := t("Disable")
		if s.Disabled {
			enable = t("Enable")
		}
		rows := []string{t("Configuration") + " ›", enable, t("Remove") + " ›"}
		if !s.Disabled {
			rows = append(rows, t("Test connection"), t("Reconnect"), t("Disconnect"), "Params JSON   "+m.params)
			rows = append(rows, mcpMethods...)
		}
		return rows
	case "remove":
		return []string{t("Back"), t("Remove") + " " + s.Name}
	case "form":
		secret := "—"
		if s.HasSecret || m.secret != "" {
			secret = "••••••"
		}
		labels := []string{t("Name") + "  " + s.Name, t("Scope") + "  " + s.Scope, "URL   " + s.Target, "—", "—", "Bearer / OAuth JSON   " + secret + "   (- clear)", t("Save")}
		if s.Transport == "stdio" {
			labels[2] = t("Command") + "   " + s.Target
			labels[3] = "Args JSON   " + m.args
			labels[4] = "Secret env   " + s.Env
			labels[5] = "Secret   " + secret + "   (- clear)"
		}
		labels[6] = fmt.Sprintf("Sampling   %t", s.Sampling)
		return append(labels, fmt.Sprintf("Roots   %t", s.Roots), t("Save only trusted servers. Enabled servers can run tools automatically and receive task data."), t("Save"))

	}
	return nil
}

func (m *mcpScreen) form(s mcp.Server) {
	m.level = "form"
	m.server = s
	m.secret = ""
	m.args = "[]"
	if len(s.Args) > 0 {
		b, _ := json.Marshal(s.Args)
		m.args = string(b)
	}
	m.rows["form"] = 0
}

func (m *mcpScreen) edit(v string) { m.editor.Set(v); m.editing = true }
func (a *app) selectMCP(i int) {
	m := &a.mcp
	switch m.level {
	case "root":
		if i == 0 {
			m.level = "add"
		} else {
			m.level = "servers"
			a.mcpRun("list")
		}
	case "add":
		m.query = ""
		if i >= 2 {
			m.edit("")
			return
		}
		transport := "stdio"
		if i == 1 {
			transport = "http"
		}
		m.form(mcp.Server{Scope: "project", Transport: transport})
	case "registry":
		if i < len(m.results) {
			m.form(m.results[i])
		}
	case "servers":
		if i == 0 {
			m.edit(m.query)
			return
		}
		m.server = m.serverAt(i - 1)
		m.level = "detail"
		m.params = "{}"
		m.rows["detail"] = 0
	case "detail":
		switch i {
		case 0:
			m.form(m.server)
		case 1:
			m.server.Disabled = !m.server.Disabled
			a.mcpRun("save")
		case 2:
			m.level = "remove"
			m.rows["remove"] = 0
		case 3:
			a.mcpRun("connect")
		case 4:
			a.mcpRun("reconnect")
		case 5:
			a.mcpRun("disconnect")
		case 6:
			m.edit(m.params)
		default:
			a.mcpRun(mcpMethods[i-7])
		}
	case "remove":
		if i == 0 {
			m.level = "detail"
		} else {
			a.mcpRun("remove")
		}
	case "form":
		s := &m.server
		if i < 2 && s.Revision != "" {
			return
		}
		switch i {
		case 0:
			m.edit(s.Name)
		case 1:
			if s.Scope == "project" {
				s.Scope = "global"
			} else {
				s.Scope = "project"
			}
		case 2:
			m.edit(s.Target)
		case 3:
			if s.Transport == "stdio" {
				m.edit(m.args)
			}
		case 4:
			if s.Transport == "stdio" {
				m.edit(s.Env)
			}
		case 5:
			m.edit("")
		case 6:
			s.Sampling = !s.Sampling
		case 7:
			s.Roots = !s.Roots
		case 9:
			var args []string
			if json.Unmarshal([]byte(m.args), &args) != nil {
				m.message = "Invalid JSON array"
				return
			}
			s.Args = args
			a.mcpRun("save")
		}
	}
}

func (m *mcpScreen) commit() bool {
	text := m.editor.String()
	switch m.level {
	case "servers":
		m.query = text
	case "add":
		if m.rows["add"] == 2 {
			m.query = text
			return true
		}
		var s mcp.Server
		if json.Unmarshal([]byte(text), &s) != nil {
			m.message = "Invalid server JSON"
			return false
		}
		s.Revision = ""
		s.Roots, s.Sampling = false, false
		s.HasSecret = false
		if s.Scope == "" {
			s.Scope = "project"
		}
		m.form(s)
	case "detail":
		if !json.Valid([]byte(text)) {
			m.message = "Invalid JSON"
			return false
		}
		m.params = text
	case "form":
		switch m.rows["form"] {
		case 0:
			m.server.Name = text
		case 2:
			m.server.Target = text
		case 3:
			m.args = text
		case 4:
			m.server.Env = text
		case 5:
			m.secret = text
		}
	}
	return true
}
