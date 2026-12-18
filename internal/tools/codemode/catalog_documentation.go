// Purpose: Generate consistent summary and Args comments from each native tool contract.
// Pattern: Pure model-documentation projection.
// Usage: Definition documents every supplied local, MCP, team or external-app tool.
// Related: internal/tools/codemode/catalog.go, internal/tools/codemode/catalog_types.go, internal/agent/tool/schema.go.
package codemode

import (
	"fmt"
	"strings"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func writeCommentLine(out catalogWriter, indent, text string) {
	for line := range strings.SplitSeq(text, "\n") {
		out.WriteString(" * ")
		out.WriteString(indent)
		out.WriteString(strings.ReplaceAll(line, "*/", `*\/`))
		out.WriteByte('\n')
	}
}

func writeToolDocumentation(out catalogWriter, tool toolapi.Definition, detailed bool) {
	out.WriteString("/** await ")
	out.WriteString(Reference(tool.Name))
	out.WriteString("(args)")
	if !detailed {
		out.WriteString(" — ")
		out.WriteString(summary(tool))
		out.WriteString(" */\n")
		return
	}
	out.WriteByte('\n')
	writeCommentLine(out, "", tool.Description)
	out.WriteString(" *\n * Args:\n")
	if len(tool.Parameters) == 0 {
		out.WriteString(" *   None.\n")
	}
	writeParameterDocumentation(out, tool.Parameters, "", "  ", tool.Native && tool.Name == "mcp")
	out.WriteString(" */\n")
}

func writeParameterDocumentation(out catalogWriter, parameters []toolapi.Parameter, parent, indent string, mcp bool) {
	for _, p := range parameters {
		name := p.Name
		if parent != "" {
			name = parent + "." + name
		}
		presence := "optional"
		if mcp && name == "server" {
			presence = "required except for list"
		} else if p.Required {
			presence = "required"
		}
		if strings.ContainsAny(name, "\n*") || strings.ContainsAny(p.Description, "\n*") {
			writeCommentLine(out, indent, name+" ("+presence+"): "+p.Description)
		} else {
			out.WriteString(" * ")
			out.WriteString(indent)
			out.WriteString(name)
			out.WriteString(" (")
			out.WriteString(presence)
			out.WriteString("): ")
			out.WriteString(p.Description)
			out.WriteByte('\n')
		}
		out.WriteString(" * ")
		out.WriteString(indent)
		out.WriteString("  Constraints: ")
		writeParameterConstraints(out, p)
		out.WriteString(".\n")
		if p.Kind == toolapi.ObjectList {
			writeParameterDocumentation(out, p.Fields, name+"[]", indent+"  ", false)
		}
	}
}

func writeParameterConstraints(out catalogWriter, p toolapi.Parameter) {
	switch p.Kind {
	case toolapi.JSONObject:
		fmt.Fprintf(out, "JSON object, max %d UTF-8 bytes", p.MaxBytes)
	case toolapi.Integer:
		fmt.Fprintf(out, "integer, %d..%d", p.Min, p.Max)
	case toolapi.ObjectList, toolapi.TextList, toolapi.IntegerList:
		fmt.Fprintf(out, "%d..%d items", p.MinimumItems(), p.Max)
		if p.Kind == toolapi.TextList {
			fmt.Fprintf(out, "; each nonblank, max %d UTF-8 bytes", min(p.MaxBytes, MaxArgumentBytes))
		}
	case toolapi.SingleLineText:
		if p.AllowEmpty {
			out.WriteString("empty or visible single line")
		} else {
			out.WriteString("visible single line")
		}
		fmt.Fprintf(out, "; max %d Unicode code points", p.Max)
	default:
		if p.AllowEmpty {
			out.WriteString("empty allowed")
		} else {
			out.WriteString("nonblank")
		}
		if p.Kind == toolapi.LiteralPath {
			out.WriteString("; no CR/LF")
		}
		fmt.Fprintf(out, "; max %d UTF-8 bytes", min(p.MaxBytes, MaxArgumentBytes))
	}
}
