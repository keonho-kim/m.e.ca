// Purpose: Verify image read admission, path boundaries and snapshots.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tools/local.
// Related: internal/tools/local/image.go, internal/tools/local/prepare.go, internal/tools/local/executor.go.
package local

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/tools/vision"
)

func TestViewImageSnapshotAndPathPolicy(t *testing.T) {
	executor, root := testExecutor(t)
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewGray(image.Rect(0, 0, 12, 10))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "shot.bin")
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	op, err := executor.Prepare(context.Background(), policy.Directory, call("view_image", `{"path":"shot.bin"}`))
	if err != nil {
		t.Fatal(err)
	}
	if op.Preparation().Diff {
		t.Fatal("image read carried a change preview")
	}
	result, err := op.Execute(context.Background())
	if err != nil || result.Started || len(result.Changes) > 0 || len(result.Images) != 1 || result.Images[0].Width != 12 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if len(result.Content) > 1024 || strings.Contains(string(result.Content), "data:image") {
		t.Fatal("binary leaked to text output")
	}
	before := append([]byte(nil), result.Images[0].Data...)
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(result.Images[0].Data, before) {
		t.Fatal("snapshot changed with its source file")
	}
	if err := os.WriteFile(filepath.Join(root, "script.sh"), []byte("echo script content\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".", "../outside", "script.sh"} {
		op, err := executor.Prepare(context.Background(), policy.Directory, call("view_image", `{"path":"`+path+`"}`))
		if err == nil {
			_, err = op.Execute(context.Background())
		}
		if err == nil {
			t.Fatalf("invalid target accepted: %s", path)
		}
	}
}

func TestSharedImageAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := make(chan struct{}, 1)
		gate <- struct{}{}
		home := t.TempDir()
		first, err := NewExecutor(t.TempDir(), home, filepath.Join(home, ".meca"), func(v string) string { return v }, Options{Images: gate})
		if err != nil {
			t.Fatal(err)
		}
		defer first.Close()
		second, err := NewExecutor(t.TempDir(), home, filepath.Join(home, ".meca"), func(v string) string { return v }, Options{Images: gate})
		if err != nil {
			t.Fatal(err)
		}
		defer second.Close()
		if first.imageReads != second.imageReads {
			t.Fatal("participants did not share their decoder budget")
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := vision.Skill(ctx, second.imageReads, nil, "blocked")
			done <- err
		}()
		synctest.Wait()
		select {
		case err := <-done:
			t.Fatal("decoder bypassed the occupied budget", err)
		default:
		}
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if len(gate) != 1 {
			t.Fatal("canceled waiter released another operation's permit")
		}
		<-gate
	})
}
