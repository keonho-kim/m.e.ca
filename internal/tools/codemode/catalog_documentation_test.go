// Purpose: Verify uniform model-facing input documentation across native, memory, team and app tools.
// Pattern: Public catalog projection contract tests.
// Usage: go test ./internal/tools/codemode -run TestCatalogDocumentation.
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

func completeDefinitions() []tool.Definition {
	definitions := local.Definitions()
	definitions = append(definitions, team.Definitions()...)
	return append(definitions, tool.Definition{Name: "app_lookup", Description: "Read app records.", Parameters: []tool.Parameter{
		{Name: "items", Kind: tool.ObjectList, Required: true, Max: 2, Fields: []tool.Parameter{
			{Name: "label", Description: "Record label.", Kind: tool.Text, Required: true, MaxBytes: 32},
		}},
	}})
}

func TestCatalogDocumentationCoversEveryToolAndNestedInput(t *testing.T) {
	definitions := completeDefinitions()
	description := codemode.Definition(definitions).Description
	start := strings.Index(description, "declare const tools: {")
	if start < 0 {
		t.Fatal("missing function declarations")
	}
	declarations := description[start:]
	if strings.Count(declarations, " * Args:\n") != len(definitions) {
		t.Fatal("not every function has an Args section")
	}
	for _, definition := range definitions {
		if !strings.Contains(declarations, definition.Name+"(args:") {
			t.Fatalf("missing tool %s", definition.Name)
		}
		for _, p := range definition.Parameters {
			if !strings.Contains(declarations, " *   "+p.Name+" (") {
				t.Fatalf("missing input %s.%s", definition.Name, p.Name)
			}
		}
	}
	for _, expected := range []string{"edits[].old_text", "domains[].domain", "items[].label", "64 Unicode code points", "4194304 UTF-8 bytes", " *   None.", "required", "optional"} {
		if !strings.Contains(declarations, expected) {
			t.Fatalf("missing documentation: %s", expected)
		}
	}
	result := api.Transform(declarations, api.TransformOptions{Loader: api.LoaderTS, LogLevel: api.LogLevelSilent})
	if len(result.Errors) > 0 {
		t.Fatalf("invalid TypeScript catalog: %+v", result.Errors)
	}
	code := codemode.Definition(nil).Parameters[0]
	if !strings.Contains(code.Description, "262144 UTF-8 bytes") {
		t.Fatal("outer code input omitted byte units")
	}
}

func TestCatalogDocumentationEscapesCommentTerminators(t *testing.T) {
	definition := tool.Definition{Name: "app_lookup", Description: "First line */\nSecond line", Parameters: []tool.Parameter{
		{Name: "value", Description: "Input */\ncontinued", Kind: tool.Text, MaxBytes: 16, Values: []string{"a*/b", "other"}},
	}}
	description := codemode.Definition([]tool.Definition{definition}).Description
	declarations := description[strings.Index(description, "declare const tools: {"):]
	if strings.Count(declarations, "/*") != 1 || strings.Count(declarations, "*/") != 2 {
		// The one extra terminator is inside the valid string literal union, outside the comment.
		t.Fatalf("unexpected comment boundaries: %s", declarations)
	}
	result := api.Transform(declarations, api.TransformOptions{Loader: api.LoaderTS, LogLevel: api.LogLevelSilent})
	if len(result.Errors) > 0 {
		t.Fatalf("metadata escaped its comment: %+v", result.Errors)
	}
	if !strings.Contains(declarations, `"a*/b" | "other"`) {
		t.Fatal("literal type values changed")
	}
}

func TestCatalogDocumentationPreservesLeadingDigitToolName(t *testing.T) {
	definition := tool.Definition{Name: "9lookup", Description: "Read app data."}
	if err := (tool.Call{ID: "name-check", Name: definition.Name}).CheckIdentity(); err != nil {
		t.Fatal(err)
	}
	description := codemode.Definition([]tool.Definition{definition}).Description
	declarations := description[strings.Index(description, "declare const tools: {"):]
	if !strings.Contains(declarations, `"9lookup"(args:`) {
		t.Fatal("tool name was changed or not quoted")
	}
	result := api.Transform(declarations, api.TransformOptions{Loader: api.LoaderTS, LogLevel: api.LogLevelSilent})
	if len(result.Errors) > 0 {
		t.Fatalf("valid tool identity produced invalid TypeScript: %+v", result.Errors)
	}
}

func BenchmarkCatalogDocumentation(b *testing.B) {
	for _, workload := range []struct {
		name  string
		tools []tool.Definition
	}{
		{"local", local.Definitions()}, {"all", completeDefinitions()},
	} {
		b.Run(workload.name, func(b *testing.B) {
			b.ReportAllocs()
			bytes := 0
			for b.Loop() {
				bytes = len(codemode.Definition(workload.tools).Description)
			}
			b.ReportMetric(float64(bytes), "description-B")
		})
	}
}
