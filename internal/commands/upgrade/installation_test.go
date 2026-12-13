// Purpose: Verify distribution switches refresh release guidance while preserving configuration and sessions.
// Pattern: Executable integration test with a local HTTPS release.
// Usage: go test ./internal/commands/upgrade -run TestUpgradeDistributionAcceptance.
// Related: internal/commands/upgrade/upgrade.go, internal/commands/install/install.go, internal/config/bootstrap/refresh_skills.go.
package upgrade

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/commands/install"
	"github.com/keonho-kim/meca/internal/distribution"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
)

func TestUpgradeDistributionAcceptance(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the release installer")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	clients := make(map[distribution.Kind]*Client)
	for _, kind := range []distribution.Kind{distribution.TUI, distribution.Server, distribution.Full} {
		binary := filepath.Join(t.TempDir(), "meca")
		tags := "godbus_no_tcp"
		if kind != distribution.Full {
			tags += "," + string(kind)
		}
		build := exec.CommandContext(ctx, "go", "build", "-tags="+tags, "-o", binary, "../../../cmd/meca")
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", kind, err, output)
		}
		body, err := os.ReadFile(binary)
		if err != nil {
			t.Fatal(err)
		}
		clients[kind] = releaseFixture(t, kind, tarball(t, archiveEntry{name: "meca", content: string(body)}), nil, nil)
	}
	home := installedFixture(t)
	t.Setenv("SHELL", "/bin/sh")
	configuration := filepath.Join(home, ".meca/config.toml")
	before, err := os.ReadFile(configuration)
	if err != nil {
		t.Fatal(err)
	}
	skillPath := filepath.Join(home, ".meca/skills/architecture/SKILL.md")
	defaultSkill, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	session := filepath.Join(home, ".meca/sessions/retained.db")
	if err := os.WriteFile(session, []byte("retained session"), 0600); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	sessions, err := sqlite.OpenSessions(filepath.Join(home, ".meca/sessions"))
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := sessions.Create(ctx, project, project)
	if err != nil {
		t.Fatal(err)
	}
	legacyID := legacy.Session().ID
	project = legacy.Session().ProjectRoot
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	group, err := sessionstate.ProjectKey(project)
	if err != nil {
		t.Fatal(err)
	}
	legacyPath := filepath.Join(home, ".meca/sessions", group, legacyID+".db")
	legacyDB, err := sql.Open("sqlite", legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacyDB.ExecContext(ctx, "DROP TABLE payload_blocks; DROP TABLE visible_timeline; DROP TABLE schema_revisions; PRAGMA user_version=28"); err != nil {
		t.Fatal(err)
	}
	if err := legacyDB.Close(); err != nil {
		t.Fatal(err)
	}
	// Return to TUI after full to cover both directions of binary replacement.
	for transition, kind := range []distribution.Kind{distribution.TUI, distribution.Server, distribution.Full, distribution.TUI} {
		t.Run(fmt.Sprintf("transition-%d-%s", transition, kind), func(t *testing.T) {
			client := clients[kind]
			passes := 1
			if kind == distribution.Full {
				passes = 2 // Keep one real reinstall of identical executable bytes.
			}
			for pass := range passes {
				if kind == distribution.Full && pass == 1 {
					// A failed attempt leaves an existing schema-29 file pending. The
					// same release must complete it on the next upgrade invocation.
					retryDB, err := sql.Open("sqlite", legacyPath)
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = retryDB.Close() })
					if _, err := retryDB.ExecContext(ctx, "DROP TABLE payload_blocks; DROP TABLE visible_timeline; DROP TABLE schema_revisions; PRAGMA user_version=30"); err != nil {
						t.Fatal(err)
					}
					if _, err := Run(ctx, home, client, kind); err == nil {
						t.Fatal("upgrade accepted an unsupported session schema")
					}
					var version int
					if err := retryDB.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 30 {
						t.Fatalf("failed upgrade changed session schema: %d: %v", version, err)
					}
					if _, err := retryDB.ExecContext(ctx, "PRAGMA user_version=29"); err != nil {
						t.Fatal(err)
					}
					if err := retryDB.Close(); err != nil {
						t.Fatal(err)
					}
					assertNoStaging(t, home)
				}
				if err := os.WriteFile(skillPath, []byte("previous installed skill"), 0600); err != nil {
					t.Fatal(err)
				}
				for _, profile := range []prompt.Profile{prompt.Single, prompt.Team} {
					for _, name := range []string{"system.md", "compaction.md"} {
						if err := os.WriteFile(filepath.Join(home, ".meca/prompts", string(profile), name), []byte("user edit"), 0600); err != nil {
							t.Fatal(err)
						}
					}
				}
				result, err := Run(ctx, home, client, kind)
				if err != nil || result.Version != "v0.0.20261026" || result.AlreadyCurrent != (pass == 1) {
					t.Fatalf("upgrade %d: %+v, %v", pass, result, err)
				}
				migrated, err := sessions.Open(ctx, project, legacyID)
				if err != nil {
					t.Fatalf("upgraded session unavailable: %v", err)
				}
				if err := migrated.Close(); err != nil {
					t.Fatal(err)
				}
				skill, err := os.ReadFile(skillPath)
				if err != nil || string(skill) != string(defaultSkill) {
					t.Fatalf("upgrade did not publish the release skill: %v", err)
				}
				for _, profile := range []prompt.Profile{prompt.Single, prompt.Team} {
					defaults := prompt.DefaultsFor(profile)
					for name, expected := range defaults.Files() {
						got, err := os.ReadFile(filepath.Join(home, ".meca/prompts", string(profile), name))
						if err != nil || string(got) != *expected {
							t.Fatalf("upgrade did not refresh %s: %v", name, err)
						}
					}
				}
				after, err := os.ReadFile(configuration)
				if err != nil || string(after) != string(before) {
					t.Fatalf("upgrade changed configuration: %v", err)
				}
				got, err := os.ReadFile(session)
				if err != nil || string(got) != "retained session" {
					t.Fatalf("upgrade changed session data: %v", err)
				}
				command := exec.CommandContext(ctx, install.BinaryPath(home), "--help")
				if output, err := command.CombinedOutput(); err != nil || !strings.Contains(string(output), "M.E.CA ("+string(kind)+")") {
					t.Fatalf("installed release is not %s: %v\n%s", kind, err, output)
				}
				command = exec.CommandContext(ctx, install.BinaryPath(home), "develop", "delayed tasks")
				command.Env = append(os.Environ(), "HOME="+home)
				if output, err := command.CombinedOutput(); err != nil || !strings.Contains(string(output), "Delayed tasks and expiring entries") {
					t.Fatalf("upgraded develop command is unusable: %v\n%s", err, output)
				}
				assertNoStaging(t, home)
			}
		})
	}
}
