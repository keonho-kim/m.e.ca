// Purpose: Verify MCP settings replacement and lossless inspection in the terminal.
// Pattern: Terminal event lifecycle scenario.
// Usage: go test ./internal/tui/session -run TestMCP.
// Related: internal/tui/session/mcp.go, internal/mcp/config.go.
package session

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/mcp"
)

func TestMCPRefreshAndInspect(t *testing.T) {
	a := &app{mcp: mcpScreen{rows: map[string]int{}}}
	s := mcp.Server{Name: "one", Scope: "project", Transport: "stdio", Target: "fixture", Args: []string{"old"}, Disabled: true, Roots: true, Sampling: true, HasSecret: true}
	a.mcp.servers = []mcp.Server{s}
	next := mcp.Server{Name: "one", Scope: "project", Transport: "stdio", Target: "fixture", Revision: "new"}
	data, err := json.Marshal([]mcp.Server{next})
	if err != nil {
		t.Fatal(err)
	}
	a.mcp.job = &mcpNotice{action: "save", data: data}
	a.receiveMCP(a.mcp.job)
	a.selectMCP(1)
	if got := a.mcp.server; got.Revision != "new" || got.Disabled || got.Sampling || got.HasSecret || got.Roots || len(got.Args) > 0 {
		t.Fatal("previous registration survived refresh", got)
	}
	output, err := mcpPreview(t.Context(), []byte(`{"id":9007199254740993}`), 80)
	if err != nil {
		t.Fatal(err)
	}
	a.mcp.job = &mcpNotice{action: "tools/call", output: output}
	a.receiveMCP(a.mcp.job)
	rows, _ := a.mcpWindow(24)
	if !strings.Contains(strings.Join(rows, ""), "9007199254740993") {
		t.Fatalf("reply changed: %q", rows)
	}
}
