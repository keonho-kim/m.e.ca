// Purpose: Verify model-facing tool definitions cannot change private external argument validation.
// Pattern: Executor schema ownership regression test.
// Usage: go test ./internal/tools/external -run TestDefinitions.
// Related: internal/tools/external/executor.go, internal/agent/tool/schema.go.
package external

import (
	"testing"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
)

func TestDefinitionsDoNotExposeValidationSchema(t *testing.T) {
	r := host.New()
	defer r.Close()
	_, err := r.Register(host.Registration{Protocol: host.Protocol, App: "app", Version: "v1", Tools: []tool.Definition{{
		Name: "canvas", Description: "Read canvas", Parameters: []tool.Parameter{{Name: "items", Kind: tool.ObjectList, Max: 64, Fields: []tool.Parameter{{Name: "name", Kind: tool.Text, MaxBytes: 32, Values: []string{"one"}}}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(r, host.Context{App: "app", ToolVersion: "v1", Revision: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	first := e.Definitions()
	first[0].Name = "changed"
	first[0].Parameters[0].Name = "changed"
	first[0].Parameters[0].Fields[0].Values[0] = "changed"
	next := e.Definitions()
	if next[0].Name != "canvas" || next[0].Parameters[0].Name != "items" || next[0].Parameters[0].Fields[0].Values[0] != "one" || !e.Owns("canvas") {
		t.Fatal("model-facing definitions changed private execution contracts", next)
	}
}
