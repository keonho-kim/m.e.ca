// Purpose: Verify recursive multi-directory creation and preparation safety.
// Pattern: Filesystem contract tests.
// Usage: go test ./internal/tools/local -run TestDirectories.
// Related: internal/tools/local/directories.go.
package local

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
)

func TestDirectories(t *testing.T) {
	e, root := testExecutor(t)
	ctx := context.Background()
	settings := policy.Directory
	c := call("create_directory", `{"path":"a/b/c"}`)
	for round := 0; round < 2; round++ {
		op, err := e.Prepare(ctx, settings, c)
		if err != nil {
			t.Fatal(err)
		}
		result, err := op.Execute(ctx)
		if err != nil {
			t.Fatal(err)
		}
		want := 3
		if round == 1 {
			want = 0
		}
		if len(result.Changes) != want {
			t.Fatalf("changes: %+v", result)
		}
	}
	if info, err := os.Stat(filepath.Join(root, "a/b/c")); err != nil || !info.IsDir() {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Prepare(ctx, settings, call("create_directory", `{"path":"file/child"}`)); err == nil {
		t.Fatal("accepted file parent")
	}
	if _, err := os.Stat(filepath.Join(root, "uncreated")); !os.IsNotExist(err) {
		t.Fatal("preflight mutated filesystem")
	}
	plan, err := e.ParallelBatch(ctx, settings, nil, []toolapi.Call{call("create_directory", `{"path":"shared/a"}`), call("create_directory", `{"path":"shared/b"}`)}, 16)
	if err != nil || plan.Count != 1 {
		t.Fatalf("shared missing parent: %v %v", plan.Count, err)
	}
}

func TestDirectoriesStaleParent(t *testing.T) {
	e, root := testExecutor(t)
	ctx := context.Background()
	settings := policy.Directory
	op, err := e.Prepare(ctx, settings, call("create_directory", `{"path":"a/b"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "other"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other", filepath.Join(root, "a")); err != nil {
		t.Fatal(err)
	}
	if _, err := op.Execute(ctx); err == nil {
		t.Fatal("accepted replaced parent")
	}
	if _, err := os.Stat(filepath.Join(root, "other/b")); !os.IsNotExist(err) {
		t.Fatal("created redirected directory")
	}
}

func TestDirectoriesRejectInvalidPath(t *testing.T) {
	e, root := testExecutor(t)
	ctx := context.Background()
	settings := policy.Directory
	for _, args := range []string{
		`{"path":"../outside"}`,
		`{"path":"bad\npath"}`,
		`{"paths":[]}`,
	} {
		if _, err := e.Prepare(ctx, settings, call("create_directory", args)); err == nil {
			t.Fatalf("accepted %s", args)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "valid")); !os.IsNotExist(err) {
		t.Fatal("invalid request created a directory")
	}
}
