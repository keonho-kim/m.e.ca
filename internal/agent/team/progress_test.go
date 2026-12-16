// Purpose: Recognize repeated evidence independently of command identity.
// Pattern: Deterministic progress-classification regression tests.
// Usage: Team tests check request-owned bounded evidence independently of model output.
// Related: internal/agent/team/progress.go, internal/agent/team/publication.go.
package team

import (
	"encoding/json"
	"testing"

	record "github.com/keonho-kim/meca/internal/agent/record"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func TestRepeatedOrEmptyCommandResultsDoNotCreateNewEvidence(t *testing.T) {
	r := testRoom(t)
	p := &Peer{ID: "Hana", room: r}
	emit := func(id, stdout string, code int) {
		t.Helper()
		output, _ := json.Marshal(map[string]any{"Stdout": stdout, "Stderr": "", "command_id": id, "StdoutPath": "/logs/" + id, "elapsed_millis": len(id)})
		event := record.Event{Kind: "tool_succeeded", Output: output, Operation: &tool.Operation{Name: "execute_command", Status: "tool_succeeded", Command: "check", Process: &tool.ProcessOutcome{CommandID: id, Status: "exited", ExitCode: code}}}
		if err := p.Emit(event); err != nil {
			t.Fatal(err)
		}
	}
	emit("empty", "", 0)
	if r.progressFactCount != 0 {
		t.Fatal("empty success was counted as progress")
	}
	emit("first", "one test passed", 0)
	first := r.progressFactCount
	if first == 0 {
		t.Fatal("new observed output was not progress")
	}
	emit("new_id", "one test passed", 0)
	if r.progressFactCount != first {
		t.Fatal("volatile command metadata renewed identical evidence")
	}
	emit("changed", "two tests passed", 0)
	if r.progressFactCount == first {
		t.Fatal("changed evidence was ignored")
	}
}

func TestExplicitFailureIsEvidenceEvenWithEmptySuccessfulProcessOutput(t *testing.T) {
	event := record.Event{Operation: &tool.Operation{
		Name: "execute_command", Status: "tool_failed", Started: true, Command: "check",
		Process: &tool.ProcessOutcome{Status: "exited", ExitCode: 0},
		Failure: &faults.Failure{Code: "capture_failed", Detail: "Could not read stdout"},
	}}
	first, found := operationProgress(event)
	if !found {
		t.Fatal("an explicit failure was classified as an empty success")
	}
	event.Operation.Failure.Detail = "Could not read stderr"
	second, found := operationProgress(event)
	if !found || first == second {
		t.Fatal("different failure facts collapsed to the same observation")
	}
}
