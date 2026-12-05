//go:build !server

// Purpose: Verify local conversation and resume startup resolves real project paths.
// Pattern: CLI boundary tests.
// Usage: go test ./internal/commands/startup.
// Related: internal/commands/startup/parse.go, internal/commands/startup/parse_test.go.
package startup

import (
	"path/filepath"
	"testing"
)

func TestStartModes(t *testing.T) {
	root := t.TempDir()
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args   []string
		resume bool
		fail   bool
	}{{nil, false, false}, {[]string{root}, false, false}, {[]string{"resume"}, true, false}, {[]string{"missing"}, false, true}, {[]string{"--bad"}, false, true}, {[]string{root, root}, false, true}} {
		mode, err := Parse(tc.args, root)
		if (err != nil) != tc.fail {
			t.Fatalf("%v: %v", tc.args, err)
		}
		if err == nil && (mode.Resume != tc.resume || !tc.resume && mode.Project != real) {
			t.Fatalf("%v: %+v", tc.args, mode)
		}
	}
}
