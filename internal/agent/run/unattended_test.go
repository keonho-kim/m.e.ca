// Purpose: Verify requests execute without an approval dependency or retired memory APIs.
// Pattern: Runtime contract tests with the shared scripted model.
// Usage: go test ./internal/agent/run -run TestCatalogOmitsRemovedMemoryTools.
// Related: internal/agent/run/start.go, internal/agent/run/runtime_fixture_test.go.
package run

import (
	"strings"
	"testing"
)

func TestCatalogOmitsRemovedMemoryTools(t *testing.T) {
	g := &generator{replies: []string{"Completed"}}
	r := fixture(g, &executor{}, &journal{})
	if _, err := r.Run(t.Context(), "Report completion", emit); err != nil {
		t.Fatal(err)
	}
	description := g.requests[0].Tools[0].Description
	for _, name := range []string{"context_status", "release_context", "search_memory", "read_memory"} {
		if strings.Contains(description, name) {
			t.Fatal("removed tool was advertised", name)
		}
	}
}
