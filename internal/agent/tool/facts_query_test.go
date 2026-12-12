// Purpose: Verify queries preserve file observations and updates retain path order.
// Pattern: State transition tests.
// Usage: go test ./internal/agent/tool.
// Related: internal/agent/tool/facts_observation.go, internal/agent/run/observations.go.
package tool

import (
	"testing"
)

func TestQueryFactsPreservesObservation(t *testing.T) {
	facts := Facts{Files: []FileFact{{Path: "a.go", Version: "v", Observation: "present"}}}
	before := facts.Files[0]
	if facts.Observe(Operation{Name: "list_command_runs"}) || facts.Files[0].Version != before.Version {
		t.Fatal("query replaced unchanged file observations")
	}
}

func TestFileFactsUpdateAndMergeNewPaths(t *testing.T) {
	facts := Facts{Files: []FileFact{{Path: "b.go", Version: "old", Changed: true, Observation: "present"}, {Path: "z.go", Version: "v", Observation: "present"}}}
	facts.Observe(Operation{CallID: "read", RunID: "run_main", Versions: map[string]string{"b.go": "new"}})
	if facts.Files[0].Version != "new" || !facts.Files[0].Changed {
		t.Fatal("single update reset observed state")
	}
	facts.Observe(Operation{CallID: "write", RunID: "run_main", Versions: map[string]string{"a.go": "1", "c.go": "2", "zz.go": "3"}})
	for i, want := range []string{"a.go", "b.go", "c.go", "z.go", "zz.go"} {
		if facts.Files[i].Path != want {
			t.Fatalf("merge reordered facts: %+v", facts.Files)
		}
	}
}
