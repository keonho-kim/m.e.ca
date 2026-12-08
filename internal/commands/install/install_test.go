// Purpose: Verify extension preparation and configuration-preserving reinstall.
// Pattern: Filesystem lifecycle integration tests.
// Usage: go test ./internal/commands/install.
// Related: internal/commands/install/install.go, internal/commands/install/uninstall.go.
package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/config/statefs"
)

func options(t *testing.T, shell string) Options {
	t.Helper()
	home := t.TempDir()
	executable := filepath.Join(t.TempDir(), "meca")
	if err := os.WriteFile(executable, []byte("test executable"), 0755); err != nil {
		t.Fatal(err)
	}
	return Options{Home: home, Executable: executable, Shell: shell, Path: "/usr/bin:/bin"}
}

func TestInstallPreparesExtensionAfterBase(t *testing.T) {
	o := options(t, "/bin/sh")
	prepared, migrated := false, false
	o.MigrateState = func(ctx context.Context, state string) error {
		if _, err := os.Stat(BinaryPath(o.Home)); err != nil {
			t.Fatal("migration ran before binary publication", err)
		}
		if err := Uninstall(ctx, o.Home); !errors.Is(err, syscall.EWOULDBLOCK) {
			t.Fatalf("uninstall during migration: %v", err)
		}
		migrated = true
		return nil
	}
	o.PrepareExtension = func(ctx context.Context, state string) error {
		if !migrated {
			t.Fatal("extension ran before session migration")
		}
		if state != filepath.Join(o.Home, statefs.DirectoryName) {
			t.Fatalf("unexpected extension state: %s", state)
		}
		for _, name := range []string{BinaryPath(o.Home), filepath.Join(state, "config.toml"), filepath.Join(o.Home, ".profile")} {
			if _, err := os.Stat(name); err != nil {
				t.Fatal(err)
			}
		}
		if err := Uninstall(ctx, o.Home); !errors.Is(err, syscall.EWOULDBLOCK) {
			t.Fatalf("uninstall during extension preparation: %v", err)
		}
		prepared = true
		return nil
	}
	if _, err := Install(t.Context(), o); err != nil || !prepared || !migrated {
		t.Fatalf("maintenance preparation completed: migrated=%t extension=%t: %v", migrated, prepared, err)
	}
}

func TestInstallMigrationFailureLeavesPublishedBinaryForRecovery(t *testing.T) {
	o := options(t, "/bin/sh")
	blocked := errors.New("session migration blocked")
	o.MigrateState = func(context.Context, string) error { return blocked }
	if _, err := Install(t.Context(), o); !errors.Is(err, blocked) {
		t.Fatalf("migration failure was lost: %v", err)
	}
	if _, err := os.Stat(BinaryPath(o.Home)); err != nil {
		t.Fatalf("new executable was not available for recovery: %v", err)
	}
	o.MigrateState = nil
	if _, err := Install(t.Context(), o); err != nil {
		t.Fatalf("failed migration prevented a later install: %v", err)
	}
}

func TestReinstallRefreshesEditedPromptsAndPreservesConfig(t *testing.T) {
	o := options(t, "/bin/zsh")
	if _, err := Install(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	configuration := filepath.Join(o.Home, ".meca/config.toml")
	before, err := os.ReadFile(configuration)
	if err != nil {
		t.Fatal(err)
	}
	session := filepath.Join(o.Home, ".meca/sessions/retained.db")
	if err := os.WriteFile(session, []byte("retained session"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"same executable", "replacement executable"} {
		t.Run(name, func(t *testing.T) {
			if name == "replacement executable" {
				if err := os.WriteFile(o.Executable, []byte(name), 0755); err != nil {
					t.Fatal(err)
				}
			}
			for _, profile := range []prompt.Profile{prompt.Single, prompt.Team} {
				defaults := prompt.DefaultsFor(profile)
				for filename := range defaults.Files() {
					if err := os.WriteFile(filepath.Join(o.Home, ".meca/prompts", string(profile), filename), []byte("Custom prompt"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := Install(t.Context(), o); err != nil {
				t.Fatal(err)
			}
			for _, profile := range []prompt.Profile{prompt.Single, prompt.Team} {
				defaults := prompt.DefaultsFor(profile)
				for filename, expected := range defaults.Files() {
					body, err := os.ReadFile(filepath.Join(o.Home, ".meca/prompts", string(profile), filename))
					if err != nil || string(body) != *expected {
						t.Fatalf("reinstall did not refresh %s/%s: %v", profile, filename, err)
					}
				}
			}
			after, err := os.ReadFile(configuration)
			if err != nil || string(before) != string(after) {
				t.Fatalf("reinstall changed configuration: %v", err)
			}
			body, err := os.ReadFile(session)
			if err != nil || string(body) != "retained session" {
				t.Fatalf("reinstall changed sessions: %v", err)
			}
		})
	}
}
