// Purpose: Exercise bounded reads and stale edit protection.
// Pattern: Local executor integration.
// Usage: go test ./internal/tools/local -run TestNative.
// Related: internal/tools/local/inspection.go, internal/tools/local/prepare.go.
package local

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/redaction"
)

func TestNativeInspection(t *testing.T) {
	project, home := t.TempDir(), t.TempDir()
	v := new(redaction.Registry)
	if err := v.Remember("private-value"); err != nil {
		t.Fatal(err)
	}
	e, err := NewExecutor(project, home, filepath.Join(home, ".meca"), v.Redact, Options{RedactRange: v.RedactRange})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	call := func(name, args string) string {
		t.Helper()
		op, err := e.Prepare(t.Context(), policy.System, tool.Call{Name: name, ID: "inspect", Arguments: json.RawMessage(args)})
		if err != nil {
			t.Fatal(err)
		}
		defer tool.Release(op)
		out, err := op.Execute(t.Context())
		if err != nil || out.Failed {
			t.Fatal(err, out.Summary)
		}
		return string(out.Content)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, "file"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("one\n둘 private-value\nthree")
	for _, args := range []string{`{"path":"inventory","paths":["README.md"]}`, `{"path":"file","start_line":0}`, `{"path":"file","start_line":2,"offset":1}`} {
		if _, err := e.Prepare(t.Context(), policy.System, tool.Call{ID: "ambiguous", Name: "read_file", Arguments: json.RawMessage(args)}); err == nil {
			t.Fatalf("accepted ambiguous read: %s", args)
		}
	}
	body := call("read_file", `{"path":"file","start_line":2,"end_line":2}`)
	if !strings.Contains(body, "둘 [redacted]") || !strings.Contains(call("read_file", `{"path":"absent"}`), `"missing"`) || strings.Contains(body, "three") {
		t.Fatal(body)
	}
	for _, args := range []string{`{}`, `{"path":""}`} {
		if !strings.Contains(call("list_directory", args), `"name":"file"`) {
			t.Fatalf("missing root file for %s", args)
		}
	}
	write(strings.Repeat("a", (128<<10)-4) + "private-value" + "끝")
	var page filePage
	if err := json.Unmarshal([]byte(call("read_file", `{"path":"file"}`)), &page); err != nil || page.Next == 0 || !strings.HasSuffix(page.Content, "[redacted]") {
		t.Fatal("unsafe page", err)
	}
	next, _ := json.Marshal(map[string]any{"path": "file", "offset": page.Next, "revision": page.Revision})
	if s := call("read_file", string(next)); strings.Contains(s, "value") || !strings.Contains(s, "끝") {
		t.Fatal(s)
	}
	write("updated")
	edit, _ := json.Marshal(map[string]any{"path": "file", "revision": page.Revision, "content": "bad"})
	if _, err := e.Prepare(t.Context(), policy.System, tool.Call{ID: "stale", Name: "write_file", Arguments: edit}); err == nil {
		t.Fatal("accepted stale edit")
	}
}
