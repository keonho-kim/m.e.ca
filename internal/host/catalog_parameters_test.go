// Purpose: Reject external catalogs whose advertised enum values cannot pass execution validation.
// Pattern: Registration trust-boundary tests.
// Usage: go test ./internal/host -run TestCatalogEnum.
// Related: internal/host/catalog.go, internal/agent/tool/arguments.go.
package host

import (
	"testing"

	"github.com/keonho-kim/meca/internal/agent/tool"
)

func TestCatalogEnumMustBeExecutable(t *testing.T) {
	for _, parameter := range []tool.Parameter{
		{Name: "direction", Kind: tool.Text, Values: []string{"down"}},
		{Name: "direction", Kind: tool.Text, MaxBytes: 2, Values: []string{"down"}},
		{Name: "count", Kind: tool.Integer, Max: 10, Values: []string{"one"}},
		{Name: "reason", Kind: tool.SingleLineText, Max: 64, Values: []string{"line\nbreak"}},
	} {
		r := New()
		_, err := r.Register(Registration{Protocol: Protocol, App: "test", Version: "v1", Tools: []tool.Definition{{Name: "app_test", Description: "Read a value", Parameters: []tool.Parameter{parameter}}}})
		r.Close()
		if err == nil {
			t.Fatal("unusable enum was registered", parameter.Name)
		}
	}
}
