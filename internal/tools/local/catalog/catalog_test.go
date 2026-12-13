// Purpose: Verify catalog isolation and the advertised and accepted action reason limits.
// Pattern: Registry ownership contract tests.
// Usage: go test ./internal/tools/local/catalog.
// Related: internal/tools/local/catalog/catalog.go, internal/tools/local/catalog/arguments.go.
package catalog

import (
	"encoding/json"
	"strings"
	"testing"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func TestCatalogDefinitionsDoNotExposePrivateSchema(t *testing.T) {
	before, err := json.Marshal(AvailableDefinitions(true, true, "sample"))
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
	for _, definition := range AvailableDefinitions(true, true, "sample") {
		mutate(definition.Parameters)
	}
	after, err := json.Marshal(AvailableDefinitions(true, true, "sample"))
	if err != nil || string(before) != string(after) {
		t.Fatal("returned definitions exposed shared mutable schemas")
	}
	if _, _, err := Parse(toolapi.Call{ID: "call_catalog", Name: "edit_file", Arguments: json.RawMessage(`{"reason":"Replace stale text","path":"a","edits":[{"old_text":"old","new_text":"new"}],"format_policy":"preserve"}`)}); err != nil {
		t.Fatal("a caller changed private argument validation:", err)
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
		var definition toolapi.Definition
		for _, candidate := range AvailableDefinitions(false, false, "") {
			if candidate.Name == tc.name {
				definition = candidate
				break
			}
		}
		if !MatchesParameters(definition) {
			t.Fatalf("missing or incompatible definition for %s", tc.name)
		}
		encoded, err := json.Marshal(definition.JSONSchema())
		var schema struct {
			Properties map[string]struct{ MaxLength int }
		}
		if err != nil || json.Unmarshal(encoded, &schema) != nil || schema.Properties["reason"].MaxLength != 64 {
			t.Fatalf("%s exposed a different reason limit: %s", tc.name, encoded)
		}
		reason := strings.Repeat("\U0001f600", 128)
		call := toolapi.Call{ID: "call_reason", Name: tc.name, Arguments: json.RawMessage("{" + tc.arguments + `,"reason":"` + reason + `"}`)}
		if _, input, err := Parse(call); err != nil || input.Reason != reason {
			t.Fatalf("%s rejected or changed a valid reason: %v", tc.name, err)
		}
	}
}

func TestRejectInvalidActionReason(t *testing.T) {
	for _, value := range []string{`null`, `"   "`, `"line\nbreak"`, `"line\u2028break"`, `"escape\u001b"`, `"\u200b"`, `"\ud800"`, `"\u202eCheck"`} {
		call := toolapi.Call{ID: "call_reason", Name: "execute_command", Arguments: json.RawMessage(`{"command":"pwd","reason":` + value + "}")}
		if _, _, err := Parse(call); err == nil {
			t.Fatalf("accepted invalid reason %q", value)
		}
	}
}
