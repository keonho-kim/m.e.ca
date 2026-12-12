// Purpose: Generate consistent summary and Args comments from each native tool contract.
// Pattern: Pure model-documentation projection.
// Usage: Definition documents every supplied local, memory, team or external-app tool.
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

func writeToolDocumentation(out catalogWriter, tool toolapi.Definition) {
	out.WriteString("/**\n")
	writeCommentLine(out, "", tool.Description)
	out.WriteString(" *\n * Args:\n")
	if len(tool.Parameters) == 0 {
		out.WriteString(" *   None.\n")
	}
	writeParameterDocumentation(out, tool.Parameters, "", "  ")
	out.WriteString(" */\n")
}

func writeParameterDocumentation(out catalogWriter, parameters []toolapi.Parameter, parent, indent string) {
	for _, p := range parameters {
		name := p.Name
		if parent != "" {
			name = parent + "." + name
		}
		presence := "optional"
		if p.Required {
			presence = "required"
		}
		writeCommentLine(out, indent, name+" ("+presence+"): "+p.Description)
		out.WriteString(" * ")
		out.WriteString(indent)
		out.WriteString("  Constraints: ")
		writeParameterConstraints(out, p)
		out.WriteString(".\n")
		if p.Kind == toolapi.ObjectList {
			writeParameterDocumentation(out, p.Fields, name+"[]", indent+"  ")
		}
	}
}

func writeParameterConstraints(out catalogWriter, p toolapi.Parameter) {
	switch p.Kind {
	case toolapi.Integer:
		fmt.Fprintf(out, "integer, 0..%d", p.Max)
	case toolapi.ObjectList, toolapi.TextList:
		minimum := 1
		if p.AllowEmpty {
			minimum = 0
		}
		fmt.Fprintf(out, "%d..%d items", minimum, p.Max)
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
