// Purpose: Require catalog admission before allocating a generated description and return failed reservations.
// Pattern: Controlled resource-boundary test.
// Usage: go test ./internal/agent/run -run TestCatalogMemoryAdmission.
// Related: internal/agent/run/context_catalog.go, internal/processmemory/aggregate.go.
package run

import (
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/processmemory"
)

func TestCatalogMemoryAdmissionPrecedesConstruction(t *testing.T) {
	before := processmemory.Reserved()
	occupied := processmemory.NewContextLease()
	defer occupied.Close()
	if err := occupied.Resize(before.Limit - before.CompletionHeadroom - before.Working - (64 << 10)); err != nil {
		t.Fatal(err)
	}
	memory := processmemory.NewContextLease()
	defer memory.Close()
	s := execution{context: contextState{contextMemory: memory, definitions: []tool.Definition{{Name: "large_catalog", Description: strings.Repeat("x", 128<<10)}}}}
	if err := s.refreshCodeDefinition(); err == nil {
		t.Fatal("oversized catalog was built without available capacity")
	}
	if s.context.codeDefinition.Description != "" || s.context.catalogBytes != 0 {
		t.Fatal("failed catalog construction retained new state")
	}
	occupied.Close()
	if err := s.refreshCodeDefinition(); err != nil {
		t.Fatal("released capacity could not be reused", err)
	}
	if len(s.context.codeDefinition.Description) == 0 || s.context.catalogBytes != int64(len(s.context.codeDefinition.Description)) {
		t.Fatal("catalog accounting does not cover its actual description")
	}
}
