// Purpose: Render TypeScript input shapes from the native parameter contract.
// Pattern: Pure catalog projection.
// Usage: Definition writes signatures after their generated input documentation.
// Related: internal/tools/codemode/catalog.go, internal/tools/codemode/catalog_documentation.go, internal/agent/tool/schema.go.
package codemode

import (
	"encoding/json"
	"strings"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func parameterType(kind toolapi.ParameterKind) string {
	switch kind {
	case toolapi.JSONObject:
		return "Record<string, unknown>"
	case toolapi.Integer:
		return "number"
	case toolapi.TextList:
		return "string[]"
	case toolapi.ObjectList:
		return "object[]"
	default:
		return "string"
	}
}

func writeFunctionName(out catalogWriter, name string) {
	identifier := name != ""
	for index, character := range name {
		if !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character == '_' || index > 0 && character >= '0' && character <= '9') {
			identifier = false
			break
		}
	}
	if identifier {
		out.WriteString(name)
		return
	}
	quoted, _ := json.Marshal(name)
	out.Write(quoted)
}

func writeObjectType(out catalogWriter, parameters []toolapi.Parameter) {
	out.WriteString("{\n")
	for _, p := range parameters {
		writeLiteral(out, p.Name)
		if !p.Required {
			out.WriteByte('?')
		}
		out.WriteString(": ")
		switch {
		case len(p.Values) > 0:
			for index, value := range p.Values {
				if index > 0 {
					out.WriteString(" | ")
				}
				writeLiteral(out, value)
			}
		case p.Kind == toolapi.ObjectList:
			writeObjectType(out, p.Fields)
			out.WriteString("[]")
		default:
			out.WriteString(parameterType(p.Kind))
		}
		out.WriteString(";\n")
	}
	out.WriteByte('}')
}

// Ordinary native names and enums need no escaping. Other values use the
// JSON encoder, including control bytes and JavaScript line separators.
func writeLiteral(out catalogWriter, s string) {
	if strings.IndexFunc(s, func(r rune) bool {
		return r < 32 || r > 126 || r == '"' || r == '\\' || r == '<' || r == '>' || r == '&'
	}) >= 0 {
		data, _ := json.Marshal(s)
		out.Write(data)
		return
	}
	out.WriteByte('"')
	out.WriteString(s)
	out.WriteByte('"')
}
