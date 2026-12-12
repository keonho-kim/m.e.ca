// Purpose: Verify system scope and an absent skill reader in a composed agent request.
// Pattern: Request composition contract test.
// Usage: go test ./internal/commands/agentrequest.
// Related: internal/commands/agentrequest/request.go, internal/tools/local/prepare.go.
package agentrequest

import (
	"testing"

	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/tools/local"
)

func TestSystemScopeAndSkillReaderSnapshot(t *testing.T) {
	configuration := config.Defaults()
	home := t.TempDir()
	tools, err := local.NewExecutor(t.TempDir(), home, home+"/.meca", func(text string) string { return text }, local.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tools.Close() })
	request := New(Options{Runtime: Runtime{Config: configuration, Vault: &credentials.Vault{}, Tools: tools}})
	if request.Runner.Skills != nil {
		t.Fatal("absent filesystem reader became a non-nil skill interface")
	}
	if request.Runner.Scope != policy.System {
		t.Fatal("request did not use system scope")
	}
}
