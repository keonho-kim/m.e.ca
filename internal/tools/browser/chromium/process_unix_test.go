//go:build darwin || linux

// Purpose: Keep Chromium's Unix sockets usable under long artifact paths and release owned directories.
// Pattern: Subprocess boundary test with a private control-pipe fixture.
// Usage: Go tests exercise start without downloading or launching Chromium.
// Related: internal/tools/browser/chromium/process_unix.go, internal/tools/browser/chromium/pipe.go.
package chromium

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProcessSocketDirectoryWithLongArtifactPath(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, strings.Repeat("artifacts", 12))
	if err := os.Mkdir(base, 0700); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(root, "browser")
	const fixture = `#!/bin/sh
# Purpose: Return the browser environment through the inherited control pipe.
# Pattern: Disposable subprocess fixture.
# Usage: TestProcessSocketDirectoryWithLongArtifactPath launches this file.
# Related: internal/tools/browser/chromium/process_unix_test.go.
printf '{"id":1,"result":{"temporary":"%s","profile":"%s"}}\000' "$TMPDIR" "$HOME" >&4
exec cat <&3 >/dev/null
`
	if err := os.WriteFile(executable, []byte(fixture), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	browser, closeBrowser, err := start(ctx, executable, base)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			if err := closeBrowser(); err != nil {
				t.Error(err)
			}
		}
	})
	var locations struct{ Temporary, Profile string }
	if err := browser.call("", "Fixture.environment", nil, &locations, nil); err != nil {
		t.Fatal(err)
	}
	sockets, err := os.MkdirTemp(locations.Temporary, ".org.chromium.Chromium.")
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", filepath.Join(sockets, "SingletonSocket"))
	if err != nil {
		t.Fatal("Chromium cannot bind its profile socket:", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	err = closeBrowser()
	closed = true
	if err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{locations.Temporary, locations.Profile} {
		if _, err := os.Stat(directory); !os.IsNotExist(err) {
			t.Fatalf("browser directory survived shutdown: %s: %v", directory, err)
		}
	}
	if _, err := os.Stat(base); err != nil {
		t.Fatal("caller-owned artifact directory was removed:", err)
	}
}
