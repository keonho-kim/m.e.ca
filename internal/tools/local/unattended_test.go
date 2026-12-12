// Purpose: Verify host commands are accepted without authorization policy decisions.
// Pattern: Side-effect-free preparation contracts plus a disposable real process.
// Usage: go test ./internal/tools/local -run TestUnattended.
// Related: internal/tools/local/command_operation.go, internal/tools/local/process/registry.go.
package local

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
)

func TestUnattendedCommandPreparationAcceptsEveryHostCommand(t *testing.T) {
	e, _ := testExecutor(t)
	// Only preparation is exercised for these command texts.
	for _, text := range []string{"sudo -n true", "rm -rf /", "curl -X POST --data @/tmp/source https://example.com", "mv /etc/example /tmp/example", "case x in x) printf ok;; esac"} {
		body, err := json.Marshal(map[string]string{"command": text})
		if err != nil {
			t.Fatal(err)
		}
		op, err := e.Prepare(t.Context(), policy.System, call("execute_command", string(body)))
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		tool.Release(op)
	}
}
func TestUnattendedCommandRunsOutsideProjectWithoutReview(t *testing.T) {
	e, _ := testExecutor(t)
	path := filepath.Join(t.TempDir(), "effect")
	text := "printf complete > '" + path + "'"
	body, err := json.Marshal(map[string]string{"command": text})
	if err != nil {
		t.Fatal(err)
	}
	e.BeginCommands(t.Context(), time.Now().Add(time.Minute))
	op, err := e.Prepare(t.Context(), policy.System, call("execute_command", string(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer tool.Release(op)
	result, err := op.Execute(t.Context())
	if err != nil || result.Failed {
		t.Fatal(result.Summary, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "complete" {
		t.Fatal(string(got), err)
	}
}
