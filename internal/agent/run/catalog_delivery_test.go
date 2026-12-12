// Purpose: Verify structured input comments reach every provider in single and team requests.
// Pattern: Public runtime-to-wire contract test with all tool families.
// Usage: go test ./internal/agent/run -run TestCatalogDocumentationDelivery.
// Related: internal/agent/run/start.go, internal/tools/codemode/catalog.go, internal/provider/protocol/request.go.
package run_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	model "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/prompt"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/run"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/provider/protocol"
	local "github.com/keonho-kim/meca/internal/tools/local/catalog"
	team "github.com/keonho-kim/meca/internal/tools/team/catalog"
)

type documentedTools struct {
	definitions []toolapi.Definition
}

func (e documentedTools) Definitions() []toolapi.Definition { return e.definitions }
func (e documentedTools) Prepare(context.Context, policy.Scope, toolapi.Call) (toolapi.Execution, error) {
	return nil, errors.New("unexpected tool execution")
}

type documentedModel struct{ request model.Request }

func (g *documentedModel) Generate(_ context.Context, request model.Request, emit func(model.Event) error) error {
	g.request = request
	return emit(model.Event{Delta: "Done", Done: true})
}

type documentationJournal struct{ messages []model.Message }

func (j *documentationJournal) ContextMessages(context.Context, string, int64, int, bool, func(int) error) ([]model.Message, error) {
	return append([]model.Message(nil), j.messages...), nil
}
func (j *documentationJournal) RecordEvent(context.Context, string, record.Event) error { return nil }
func (j *documentationJournal) Commit(_ context.Context, _ string, entries []record.Entry) error {
	for _, entry := range entries {
		if entry.Message != nil {
			j.messages = append(j.messages, *entry.Message)
		}
	}
	return nil
}
func hasDocumentedCatalog(value any, description string) bool {
	switch value := value.(type) {
	case map[string]any:
		if value["name"] == "codemode" && value["description"] == description {
			return true
		}
		for _, child := range value {
			if hasDocumentedCatalog(child, description) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if hasDocumentedCatalog(child, description) {
				return true
			}
		}
	}
	return false
}

func TestCatalogDocumentationDelivery(t *testing.T) {
	definitions := local.Definitions()
	definitions = append(definitions, team.Definitions()...)
	definitions = append(definitions, toolapi.Definition{Name: "app_lookup", Description: "Read external app data.", Parameters: []toolapi.Parameter{
		{Name: "key", Description: "App record key.", Kind: toolapi.Text, Required: true, MaxBytes: 128},
	}})
	for _, profile := range []prompt.Profile{prompt.Single, prompt.Team} {
		t.Run(string(profile), func(t *testing.T) {
			g := &documentedModel{}
			templates := prompt.DefaultsFor(profile)
			r := run.Runner{Generator: g, Tools: documentedTools{definitions}, Journal: &documentationJournal{}, Session: "s", Model: "m",
				ImageInput: true, Prompts: &templates, Scope: policy.Directory, Redact: func(s string) string { return s }}
			if _, err := r.Run(t.Context(), "Inspect the declared tool contracts", func(record.Event) error { return nil }); err != nil {
				t.Fatal(err)
			}
			request := g.request
			if len(request.Tools) != 1 || request.Tools[0].Name != "codemode" {
				t.Fatalf("unexpected model tools: %v", request.Tools)
			}
			description := request.Tools[0].Description
			for _, required := range []string{"read `meca:development` before creating", "inline code, shell scripts, temporary scripts, tests", "regardless of language or runtime"} {
				if !strings.Contains(request.Messages[0].Content, required) {
					t.Fatalf("provider request omits %s", required)
				}
			}
			if profile == prompt.Team && !strings.Contains(request.Messages[0].Content, "A teammate's report of reading a skill does not supply its instructions") {
				t.Fatal("team request omitted individual skill-reading responsibility")
			}
			if strings.Count(description, " * Args:\n") != len(definitions) {
				t.Fatal("a tool family lost its Args documentation")
			}
			for _, definition := range definitions {
				name := definition.Name
				if !strings.Contains(description, name+"(args:") {
					t.Fatalf("missing %s", name)
				}
			}
			for _, provider := range connection.Providers() {
				t.Run(string(provider.Kind), func(t *testing.T) {
					var encoder protocol.Encoder
					defer encoder.Clear()
					messages, err := encoder.Messages(provider.Kind, request.ModelID, request.Messages)
					if err != nil {
						t.Fatal(err)
					}
					_, body, err := encoder.Encode(provider.Kind, "https://provider.test", nil, request, messages, protocol.Controls{})
					if err != nil {
						t.Fatal(err)
					}
					raw, err := io.ReadAll(body.Reader())
					if err != nil {
						t.Fatal(err)
					}
					var wire map[string]any
					if err := json.Unmarshal(raw, &wire); err != nil {
						t.Fatal(err)
					}
					if !hasDocumentedCatalog(wire["tools"], description) {
						t.Fatal("provider changed the documented catalog")
					}
					if !strings.Contains(string(raw), "read `meca:development` before creating") {
						t.Fatal("provider omitted the skill-reading requirement")
					}
				})
			}
		})
	}
}
