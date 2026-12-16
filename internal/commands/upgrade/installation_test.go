// Purpose: Verify a downloaded distribution installs and starts.
// Pattern: Executable integration test with a local HTTPS release.
// Usage: go test ./internal/commands/upgrade -run TestUpgradeDistributionAcceptance.
// Related: internal/commands/upgrade/upgrade.go, internal/commands/install/install.go, internal/commands/upgrade/reinstall_test.go.
package upgrade

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/commands/install"
	"github.com/keonho-kim/meca/internal/distribution"
)

func TestUpgradeDistributionAcceptance(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the release installer")
	}
	ctx := t.Context()
	binary := filepath.Join(t.TempDir(), "meca")
	build := exec.CommandContext(ctx, "go", "build", "-tags=godbus_no_tcp,tui", "-o", binary, "../../../cmd/meca")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	body, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	home := installedFixture(t)
	t.Setenv("SHELL", "/bin/sh")
	archive := tarball(t, archiveEntry{name: "meca", content: string(body)})
	client := releaseFixture(t, distribution.TUI, archive, nil, nil)
	if _, err := Run(ctx, home, client, distribution.TUI); err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(ctx, install.BinaryPath(home), "--help")
	command.Env = append(os.Environ(), "HOME="+home)
	if output, err := command.CombinedOutput(); err != nil || !strings.Contains(string(output), "M.E.CA (tui)") {
		t.Fatalf("installed TUI: %v\n%s", err, output)
	}
	assertNoStaging(t, home)
}
