// Purpose: Own MCP method exposure, arguments and read classification.
// Pattern: Static method catalog shared by settings, model calls and admission.
// Usage: The model, terminal and server project their own allowed operations.
// Related: internal/mcp/operations.go, internal/tools/local/catalog/mcp.go, internal/tools/mcptool/execute.go.
package mcp

type Method struct {
	Name     string
	Metadata bool
	Input    string
}

const (
	GenericInput = "params?:Record<string,unknown>"
	inspectOnly  = ""
)

// Input describes the model-facing contract. An empty input hides the
// operation from the model. STDIO metadata can still start local programs.
var methodsCatalog = []Method{
	{"tools/search", true, "params:{query:string;cursor?:string}"},
	{"tools/call", false, "params:{name:string;arguments?:Record<string,unknown>}"},
	{"tools/list", true, GenericInput},
	{"list", true, "server?:never"},
	{"skills/list", true, GenericInput},
	{"skills/get", false, GenericInput},
	{"skills/read", false, GenericInput},
	{"resources/list", true, GenericInput},
	{"resources/read", false, GenericInput},
	{"resources/templates/list", true, GenericInput},
	{"prompts/list", true, GenericInput},
	{"prompts/get", false, GenericInput},
	{"completion/complete", false, GenericInput},
	{"events/list", false, GenericInput},
	{"events/poll", false, GenericInput},
	{"tasks/get", false, GenericInput},
	{"tasks/update", false, GenericInput},
	{"tasks/cancel", false, GenericInput},
	{"tasks/list", false, GenericInput},
	{"resources/subscribe", false, inspectOnly},
	{"resources/unsubscribe", false, inspectOnly},
	{"notifications", false, inspectOnly},
	{"server-card", false, inspectOnly},
	{"events/subscribe", false, inspectOnly},
	{"events/unsubscribe", false, inspectOnly},
}

func ModelMethods() []Method {
	var out []Method
	for _, m := range methodsCatalog {
		if m.Input != inspectOnly {
			out = append(out, m)
		}
	}
	return out
}

func IsMetadata(action string) bool {
	for _, m := range methodsCatalog {
		if m.Name == action {
			return m.Metadata
		}
	}
	return false
}

func InspectorMethods() []string {
	out := []string{"tools/list"}
	for _, m := range methodsCatalog {
		if m.Name != "tools/list" && m.Name != "list" {
			out = append(out, m.Name)
		}
	}
	return out
}
