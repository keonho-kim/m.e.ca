// Purpose: Verify only valid native calls reach tool preparation.
// Pattern: Runtime trust-boundary test.
// Usage: go test ./internal/agent/run -run TestNativeEntry.
// Related: internal/agent/tool/arguments.go, internal/agent/run/codemode.go, internal/agent/run/context.go.
package run

import (
	"context"
	"strings"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestNativeEntryRejectsUnknownToolAndExtraArguments(t *testing.T) {
	g := &generator{replies: []string{
		nativeCall("missing_tool", nil),
		nativeCall("inspect_fixture", map[string]any{"path": "a", "unexpected": true}),
		nativeCall("inspect_fixture", map[string]any{"path": "a"}), "Review the file",
	}}
	e, j := &executor{}, &journal{}
	result, err := fixture(g, e, j).Run(context.Background(), "inspect", emit)
	if err != nil || result.Status != runrecord.Answered || e.prepared != 1 || e.calls[0].Name != "inspect_fixture" {
		t.Fatalf("result=%+v calls=%+v err=%v", result, e.calls, err)
	}
	for _, index := range []int{0, 1, 2, 3} {
		if len(g.requests[index].Tools) == 0 {
			t.Fatal("native definitions missing from request")
		}
	}
	if len(g.requests) != 4 {
		t.Fatal("unexpected separate grounding generation")
	}
}

func TestNativeEntryRedirectsInnerToolToCodeMode(t *testing.T) {
	g := &generator{replies: []string{
		`native:{"name":"inspect_fixture","arguments":{"path":"a"}}`,
		codeCall(`return await tools.inspect_fixture({path:"a"})`), "Done",
	}}
	e := &executor{}
	result, err := fixture(g, e, &journal{}).Run(t.Context(), "inspect", emit)
	if err != nil || result.Status != runrecord.Answered || e.executed != 1 || len(g.requests) < 2 {
		t.Fatalf("result=%+v calls=%+v err=%v", result, e.calls, err)
	}
	for _, m := range g.requests[1].Messages {
		if m.Role == "tool" && strings.Contains(m.Content, "codemode") && strings.Contains(m.Content, "tools.inspect_fixture(") {
			return
		}
	}
	t.Fatal("missing code-mode correction")
}
