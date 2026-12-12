// Purpose: Build an immutable catalog with nested model and tool values for ownership checks.
// Pattern: Shared deterministic host fixture.
// Usage: Catalog benchmarks and snapshot tests share the same registration workload.
// Related: internal/host/catalog_test.go, internal/host/registry_bench_test.go.
package host

import (
	"fmt"
	"testing"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/provider/connection"
)

func catalogFixture(t testing.TB) (*Registry, Connection) {
	t.Helper()
	value := Registration{Protocol: Protocol, App: "benchmark", Version: "v1"}
	for i := range 128 {
		value.Models = append(value.Models, Model{Ref: fmt.Sprintf("chat-%d", i), Source: "fixture", Info: connection.ModelInfo{
			ID: fmt.Sprintf("model-%d", i), ThoughtSummary: new(true),
			Reasoning: &connection.Reasoning{On: true, Off: true, Levels: []string{"low", "high"}, DefaultOn: new(false)},
		}})
	}
	for i := range 64 {
		value.Tools = append(value.Tools, tool.Definition{Name: fmt.Sprintf("tool_%d", i), Description: "Read app data", Parameters: []tool.Parameter{
			{Name: "items", Kind: tool.ObjectList, Max: 64, Fields: []tool.Parameter{{Name: "name", Kind: tool.Text, MaxBytes: 32, Values: []string{"a", "b"}}}},
		}})
	}
	r := New()
	t.Cleanup(r.Close)
	c, err := r.Register(value)
	if err != nil {
		t.Fatal(err)
	}
	return r, c
}
