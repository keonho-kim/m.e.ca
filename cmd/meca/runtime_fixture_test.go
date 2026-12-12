// Purpose: Prepare private configuration, real prompts and session storage for executable tests.
// Pattern: Per-test filesystem fixture with opt-in bundled skills.
// Usage: Team, conversation, external host and browser tests supply a fresh temporary home.
// Related: internal/config/bootstrap/bootstrap.go, internal/config/prompts/prompts.go, internal/storage/sqlite/catalog.go.
package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/config/bootstrap"
	"github.com/keonho-kim/meca/internal/config/prompts"
	"github.com/keonho-kim/meca/internal/config/statefs"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
)

func runtimeFixture(t *testing.T, home string, bundledSkills bool) (config.Config, string, *sqlite.Sessions) {
	t.Helper()
	state := filepath.Join(home, statefs.DirectoryName)
	cfg := config.Defaults()
	if bundledSkills {
		var err error
		cfg, err = bootstrap.Initialize(t.Context(), home)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		if err := config.Save(state, cfg); err != nil {
			t.Fatal(err)
		}
		root, err := statefs.Open(state)
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(prompts.Bootstrap(root), root.Close()); err != nil {
			t.Fatal(err)
		}
	}
	sessions, err := sqlite.OpenSessions(filepath.Join(state, "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	return cfg, state, sessions
}
