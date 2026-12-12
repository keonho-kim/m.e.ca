// Purpose: Verify public team commands and accepted collaboration arguments.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tools/team/catalog.
// Related: internal/tools/team/catalog/catalog.go, internal/tools/team/executor.go, internal/tools/team/catalog/arguments.go.
package catalog

import (
	"reflect"
	"testing"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func TestTeamCatalogHasOnlyPublicCollaborationTools(t *testing.T) {
	definitions := Definitions()
	names := make([]string, 0, len(definitions))
	for _, item := range definitions {
		names = append(names, item.Name)
		if !IsTool(item.Name) {
			t.Fatal("catalog and dispatcher differ")
		}
	}
	if !reflect.DeepEqual(names, []string{"add_team_member", "leave_team", "list_team_members", "read_team_messages", "set_work", "discuss"}) {
		t.Fatal(names)
	}
	original := definitions[0].Parameters[0].Description
	definitions[0].Parameters[0].Description = "changed by caller"
	if fresh := Definitions(); fresh[0].Parameters[0].Description != original {
		t.Fatal("request mutated the private schema")
	}
}

func TestDiscussionAndContractArguments(t *testing.T) {
	for _, call := range []toolapi.Call{
		{Name: "discuss", Arguments: []byte(`{"message":"The existing API uses 423.","reply_to":184,"mentions":["Hana"]}`)},
		{Name: "discuss", Arguments: []byte(`{"message":"I found an alternative implementation."}`)},
		{Name: "set_work", Arguments: []byte(`{"summary":"Implement login errors","paths":["src/auth"],"contract":"Locked accounts return 423","reply_to":185}`)},
	} {
		if _, err := Parse(call); err != nil {
			t.Fatalf("%s: %v", call.Name, err)
		}
	}
	for _, arguments := range []string{
		`{"message":"Check this","reply_to":-1}`,
		`{"message":"Check this","reply_to":"184"}`,
		`{"message":"Check this","sender":"Hana"}`,
		`{"message":"Check this","mentions":["Hana",3]}`,
	} {
		if _, err := Parse(toolapi.Call{Name: "discuss", Arguments: []byte(arguments)}); err == nil {
			t.Fatal("invalid discussion accepted:", arguments)
		}
	}
}
