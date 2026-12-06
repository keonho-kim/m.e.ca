// Purpose: Verify named direct-provider discovery retains its selection without an external host reference.
// Pattern: Server use-case regression test with a controlled discovery boundary.
// Usage: go test ./internal/commands/server -run TestDiscoverDirectModelByName.
// Related: internal/commands/server/discovery.go, internal/commands/server/fixture_test.go.
package server

import (
	"context"
	"testing"

	"github.com/keonho-kim/meca/internal/config/credentials"
	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/provider/setup"
)

func TestDiscoverDirectModelByName(t *testing.T) {
	s := detailFixture(&detailHistory{}, &credentials.Vault{})
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	called := false
	s.options.Discover = func(_ context.Context, selected connection.Selection, credential string, _ setup.Defaults) ([]connection.ModelInfo, *connection.Selection, error) {
		called = true
		if selected.External != nil || selected.Connection.Kind != connection.Ollama || selected.Model != "served-model" || credential != "fixture-key" {
			t.Fatal("named discovery changed its direct-provider selection", selected, credential)
		}
		return []connection.ModelInfo{{ID: "served-model"}}, nil, nil
	}
	values, err := s.Discover(t.Context(), ModelSettings{Provider: "ollama", Name: "served-model", Credential: "fixture-key"})
	if err != nil || !called || len(values) != 1 || values[0].ID != "served-model" {
		t.Fatal("named direct-provider discovery failed", values, called, err)
	}
}
