// Purpose: Verify incremental command output, masking and durable completion.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tools/local.
// Related: internal/tools/local/command_archive.go, internal/agent/run/execution_result.go, internal/tools/local/command_incremental.go.
package local

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/tools/local/process"
)

func TestCompletedCommandDefersCaptureUntilCommit(t *testing.T) {
	e, _ := testExecutor(t)
	op, err := e.Prepare(context.Background(), policy.System, call("execute_command", `{"command":"head -c 4194304 /dev/zero"}`))
	if err != nil {
		t.Fatal(err)
	}
	result, err := op.Execute(context.Background())
	if err != nil || result.Process == nil || result.Process.Status != "exited" {
		t.Fatalf("command failed: %+v %v", result.Process, err)
	}
	if len(result.Capture) != 0 || len(result.Content) > 1024*1024 {
		t.Fatalf("completed result retained its full original output: content=%d capture=%d", len(result.Content), len(result.Capture))
	}
	id := result.Process.CommandID
	if len(e.CommandActivity()) != 1 {
		t.Fatal("command was acknowledged before the runtime could commit it")
	}
	original, err := e.CommandCapture(t.Context(), id)
	if err != nil || len(original) < 4*1024*1024 || !json.Valid(original) {
		t.Fatal("deferred original missing", err)
	}
	if err = e.AcknowledgeCommand(id); err != nil {
		t.Fatal(err)
	}
	if len(e.CommandActivity()) != 0 {
		t.Fatal("committed command handle was retained")
	}
	if original, err = e.CommandCapture(t.Context(), id); err != nil || len(original) != 0 {
		t.Fatal("acknowledged capture was retained", err)
	}
}

func TestIncrementalCaptureMasksCredentialAcrossDeltas(t *testing.T) {
	e, _ := testExecutor(t)
	vault := &credentials.Vault{}
	if err := vault.Remember("private-api-key"); err != nil {
		t.Fatal(err)
	}
	e.newChunkMask = vault.NewChunkMask
	e.redactionVersion = vault.RedactionVersion
	e.redact = vault.Redact
	var mask func(string, bool) string
	firstText := strings.Repeat("line\n", 12000) + "private-api-"
	first, err := e.projectIncrementalCapture("cmd_incremental", "stdout", liveCapture{}, process.Capture{Revision: 1, Text: firstText, Total: int64(len(firstText))}, &mask)
	if err != nil || first.path == "" {
		t.Fatal(err)
	}
	before, err := os.Stat(first.path)
	if err != nil {
		t.Fatal(err)
	}
	next, err := e.projectIncrementalCapture("cmd_incremental", "stdout", first, process.Capture{Revision: 2, Text: "key\nupdated", Append: true, Offset: first.rawBytes, Total: int64(len(firstText) + 11)}, &mask)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(next.path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("delta rewrote the entire archive", err)
	}
	body, err := os.ReadFile(next.path)
	if err != nil || strings.Contains(string(body), "private-api-") || !strings.Contains(string(body), "[redacted]") || !strings.HasSuffix(string(body), "updated") {
		t.Fatal("split credential or new output lost", err)
	}
}

func TestCommandArchiveFailureBecomesAcknowledgedCompletion(t *testing.T) {
	e, project := testExecutor(t)
	e.BeginCommands(t.Context(), time.Now().Add(time.Minute))
	e.commands.Save = func(string, string, process.Output, error) error { return errors.New("injected archive failure") }
	id, err := e.commands.Start(t.Context(), process.Command{Directory: project, Text: "printf harmless", Env: os.Environ()}, process.CallIdentity{CallID: "old", ExecutionID: "old_execution"})
	if err != nil {
		t.Fatal(err)
	}
	done, err := e.commands.Done(id)
	if err != nil {
		t.Fatal(err)
	}
	<-done
	completed, err := e.CollectCommands()
	if err != nil || len(completed) != 1 || !completed[0].Result.Failed || completed[0].Result.Failure == nil {
		t.Fatalf("archive failure must remain a typed collectible result: %+v %v", completed, err)
	}
	if completed[0].ExecutionID != "old_execution" || !completed[0].Result.Started {
		t.Fatal("archive failure lost execution provenance")
	}
	if err := e.AcknowledgeCommand(id); err != nil {
		t.Fatal(err)
	}
	e.StopCommands()
	e.commands.Save = e.archiveCommand
	e.BeginCommands(t.Context(), time.Now().Add(time.Minute))
	defer e.StopCommands()
	if results, err := e.CollectCommands(); err != nil || len(results) != 0 {
		t.Fatalf("old failure poisoned the next request: %+v %v", results, err)
	}
}
