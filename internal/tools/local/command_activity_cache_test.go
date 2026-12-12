// Purpose: Reuse command-label masking only while the vault revision is unchanged.
// Pattern: Metadata-only cache invalidation regression.
// Usage: go test ./internal/tools/local.
// Related: internal/tools/local/commands.go, internal/tools/local/command_live.go.
package local

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/tools/local/process"
)

func TestCommandActivityMaskTracksVaultRevision(t *testing.T) {
	e, _ := testExecutor(t)
	e.BeginCommands(t.Context(), time.Now().Add(time.Minute))
	defer e.StopCommands()
	id, err := e.commands.Start(t.Context(), e.project, "sleep 60 # private", os.Environ(), process.CallIdentity{CallID: "call"})
	if err != nil {
		t.Fatal(err)
	}
	version, scans := 0, 0
	e.redactionVersion = func() int { return version }
	e.redact = func(text string) string {
		scans++
		if version > 0 {
			return strings.ReplaceAll(text, "private", "[redacted]")
		}
		return text
	}
	e.CommandActivity()
	e.CommandActivity()
	if scans != 1 {
		t.Fatal("unchanged command label was scanned again", scans)
	}
	version++
	if runs := e.CommandActivity(); scans != 2 || strings.Contains(runs[0].Command, "private") {
		t.Fatal("vault revision reused an unsafe label", scans, runs)
	}
	e.StopCommands()
	if err := e.AcknowledgeCommand(id); err != nil {
		t.Fatal(err)
	}
	if len(e.liveOutputs.values) != 0 {
		t.Fatal("acknowledged command retained metadata cache")
	}
}
