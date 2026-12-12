// Purpose: Verify supported tool names and independent native argument-validation schemas.
// Pattern: Registry ownership contract tests.
// Usage: go test ./internal/tools/local/catalog.
// Related: internal/tools/local/catalog/catalog.go, internal/tools/local/catalog/arguments.go.
package catalog

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func TestCatalogDefinitionsDoNotExposePrivateSchema(t *testing.T) {

	before, err := json.Marshal(Definitions())
	if err != nil {
		t.Fatal(err)
	}
	var mutate func([]toolapi.Parameter)
	mutate = func(parameters []toolapi.Parameter) {
		for i := range parameters {
			parameters[i].Name = "modified"
			for j := range parameters[i].Values {
				parameters[i].Values[j] = "modified"
			}
			mutate(parameters[i].Fields)
		}
	}
	for _, definition := range Definitions() {
		mutate(definition.Parameters)
	}
	after, err := json.Marshal(Definitions())
	if err != nil || string(before) != string(after) {
		t.Fatal("returned definitions exposed shared mutable schemas")
	}
	if _, _, err := Parse(toolapi.Call{ID: "call_catalog", Name: "edit_file", Arguments: json.RawMessage(`{"reason":"Replace stale text","path":"a","edits":[{"old_text":"old","new_text":"new"}],"format_policy":"preserve"}`)}); err != nil {
		t.Fatal("a caller changed private argument validation:", err)
	}
}

func TestCatalogAdvertisesSupportedTools(t *testing.T) {
	var names []string
	for _, definition := range Definitions() {
		names = append(names, definition.Name)
	}
	slices.Sort(names)
	want := []string{"browser_action", "browser_inspect", "cancel_command", "create_directory", "edit_file", "execute_command", "list_command_runs", "list_skills", "load_skill", "read_skill_file", "view_image", "wait_command", "web_fetch", "write_file"}
	if !slices.Equal(names, want) {
		t.Fatalf("advertised tools = %v; want %v", names, want)
	}
}

func TestActionReasonContract(t *testing.T) {
	for _, tc := range []struct {
		name, arguments string
	}{
		{"execute_command", `"command":"pwd"`},
		{"write_file", `"path":"note.txt","content":"ready"`},
		{"edit_file", `"path":"note.txt","edits":[{"old_text":"ready","new_text":"done"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			definition := Definitions(tc.name)[0]
			if definition.Parameters[0].Name != "reason" || definition.Parameters[0].Max != 64 || !MatchesParameters(definition) {
				t.Fatal("private acceptance changed the advertised reason contract")
			}
			encodedSchema, err := json.Marshal(definition.JSONSchema())
			var schema struct {
				Properties map[string]struct{ MaxLength int }
			}
			if err != nil || json.Unmarshal(encodedSchema, &schema) != nil || schema.Properties["reason"].MaxLength != 64 {
				t.Fatalf("provider schema exposed a different reason limit: %s", encodedSchema)
			}
			call := toolapi.Call{ID: "call_reason", Name: tc.name}
			for _, value := range []string{"", `null`, `""`, `"   "`, `"line\nbreak"`, `"line\u2028break"`, `"escape\u001b"`, `"\u200b"`, `"\ud800"`, `"\u202eCheck"`, `"` + strings.Repeat("한", 129) + `"`} {
				body := tc.arguments
				if value != "" {
					body += `,"reason":` + value
				}
				call.Arguments = json.RawMessage("{" + body + "}")
				if _, _, err := Parse(call); err == nil || !strings.Contains(err.Error(), "reason") {
					t.Fatalf("invalid reason %q returned %v", value, err)
				}
			}
			for _, reason := range []string{strings.Repeat("한", 64), strings.Repeat("한", 65), "Fix DB-untouched assertions to treat missing entries table as zero rows", strings.Repeat("한", 128), strings.Repeat("😀", 128)} {
				encoded, err := json.Marshal(reason)
				if err != nil {
					t.Fatal(err)
				}
				call.Arguments = json.RawMessage("{" + tc.arguments + `,"reason":` + string(encoded) + "}")
				if _, input, err := Parse(call); err != nil || input.Reason != reason {
					t.Fatalf("reason was rejected or changed: %q, %v", input.Reason, err)
				}
			}
		})
	}
}
