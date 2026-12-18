// Purpose: Verify team prompts inherit shared instructions and compaction defaults.
// Pattern: Prompt composition tests.
// Usage: go test ./internal/agent/prompt -run TestTeamSystem.
// Related: internal/agent/prompt/defaults.go, internal/agent/prompt/prompt.go, internal/config/prompts/prompts_test.go.
package prompt

import (
	"strings"
	"testing"
)

func TestTeamSystemExtendsSingleInstructionsExactlyOnce(t *testing.T) {
	single, team := DefaultsFor(Single), DefaultsFor(Team)
	supplement, ok := strings.CutPrefix(team.System, single.System)
	if !ok || strings.TrimSpace(supplement) == "" {
		t.Fatal("team instructions must extend the common guidance")
	}
	if strings.Contains(supplement, single.System) {
		t.Fatal("team system repeated the common instructions")
	}
	if team.Compaction != single.Compaction {
		t.Fatal("compaction defaults diverged between modes")
	}
}
