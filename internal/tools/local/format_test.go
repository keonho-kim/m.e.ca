// Purpose: Verify format metadata and frozen file previews match the bytes written.
// Pattern: File tool integration contract tests.
// Usage: go test ./internal/tools/local -run TestFormat.
// Related: internal/tools/local/candidate.go, internal/tools/local/textedit/edit.go.
package local

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/policy"
)

func TestFormatLastLineIsPreservedBeforeExecution(t *testing.T) {
	executor, root := testExecutor(t)
	path := filepath.Join(root, "a")
	if err := os.WriteFile(path, []byte("old\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	edit := observedEdit(t, executor, "a", 1, 1, "new")
	op, err := executor.Prepare(context.Background(), policy.Directory, edit)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := op.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new\r\n" {
		t.Fatalf("%q %v", got, err)
	}
}
func TestFormatLiteralChangeRequiresExplicitArgument(t *testing.T) {
	executor, root := testExecutor(t)
	path := filepath.Join(root, "a")
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	settings := policy.Directory
	if _, err := executor.Prepare(context.Background(), settings, call("write_file", `{"path":"a","content":"new\n"}`)); err == nil {
		t.Fatal("implicit format change accepted")
	}
	op, err := executor.Prepare(context.Background(), settings, call("write_file", `{"path":"a","content":"new\n","format_policy":"literal"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(op.Preparation().Preview, "final newline: false -> true") {
		t.Fatal("format change missing from preview")
	}
	if _, err := op.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new\n" {
		t.Fatalf("%q %v", got, err)
	}
}
