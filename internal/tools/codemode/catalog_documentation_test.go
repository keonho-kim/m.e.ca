// Purpose: Verify callable native, team and app declarations in the model-facing catalog.
// Pattern: Public catalog projection contract tests.
// Usage: go test ./internal/tools/codemode -run TestCatalogDeclarations.
// Related: internal/tools/codemode/catalog.go, internal/tools/codemode/catalog_documentation.go, internal/agent/tool/schema.go.
package codemode_test

import (
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/tools/codemode"
	local "github.com/keonho-kim/meca/internal/tools/local/catalog"
	team "github.com/keonho-kim/meca/internal/tools/team/catalog"
)

func TestCatalogDeclarationsAreUsable(t *testing.T) {
	definitions := append(local.AvailableDefinitions(true, true, "sample"), team.Definitions()...)
	// A valid app name can begin with a digit. Text supplied by the app must
	// stay inside the comment even when it contains a comment terminator.
	definitions = append(definitions, tool.Definition{
		Name: "9lookup", Description: "First line */\nSecond line",
		Parameters: []tool.Parameter{{Name: "items", Kind: tool.ObjectList, Required: true, Max: 2, Fields: []tool.Parameter{
			{Name: "value", Description: "Choose */ an item", Kind: tool.Text, Required: true, MaxBytes: 32, Values: []string{"a*/b", "other"}},
		}}},
	})
	description := codemode.SizedDefinition(definitions, codemode.DefinitionBytes(definitions)).Description
	resultLookup, err := codemode.Run(t.Context(), `
 const names = catalog.search("set_work");
 return [names.includes("set_work"), await catalog.browse("tools/set_work")];
 `, definitions, nil)
	if err != nil || !strings.Contains(string(resultLookup.Value), "[true,") || !strings.Contains(string(resultLookup.Value), "set_work(args:") || !strings.Contains(string(resultLookup.Value), "Constraints:") {
		t.Fatalf("missing dynamic help: %s %v", resultLookup.Value, err)
	}

	start := strings.Index(description, "type ModelInput<")
	if start < 0 {
		t.Fatal("missing model input declarations")
	}
	declarations := description[start:]
	for _, name := range []string{"load_skill", "edit_file", "set_work", `"9lookup"`} {
		if !strings.Contains(declarations, name+"(args:") {
			t.Errorf("missing callable %s", name)
		}
	}
	if !strings.Contains(declarations, "items[].value") || !strings.Contains(declarations, `"a*/b"`) {
		t.Fatal("nested input or literal alternatives lost")
	}
	result := api.Transform(declarations, api.TransformOptions{Loader: api.LoaderTS, LogLevel: api.LogLevelSilent})
	if len(result.Errors) > 0 {
		t.Fatalf("invalid declarations: %+v", result.Errors)
	}
}
