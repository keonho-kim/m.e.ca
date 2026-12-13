// Purpose: Project short catalog entries and resolve exact help from the current executable definitions.
// Pattern: Read-only request-local lookup.
// Usage: Code Mode installs catalog.search and catalog.describe without admitting host operations.
// Related: internal/tools/codemode/catalog.go, internal/tools/codemode/runtime.go.
package codemode

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func inlineHelp(d tool.Definition) bool {
	if !d.Native {
		return len(d.Description) <= 256 && len(d.Parameters) <= 4
	}
	switch d.Name {
	case "execute_command", "write_file", "edit_file", "list_skills", "load_skill", "read_skill_file", "mcp":
		return true
	}
	return false
}

func summary(d tool.Definition) string {
	text, _, _ := strings.Cut(d.Description, "\n")
	if i := strings.Index(text, ". "); i >= 0 {
		text = text[:i+1]
	}
	if len(text) > 144 {
		n := 144
		for !utf8.RuneStart(text[n]) {
			n--
		}
		text = text[:n] + "…"
	}
	return strings.ReplaceAll(text, "*/", "* /")
}

func writeHelp(out catalogWriter, d tool.Definition) {
	out.WriteString(d.ResultDeclaration)
	writeToolDocumentation(out, d)
	writeSignature(out, d)
}

func lookup(defs []tool.Definition) func([]any) (any, error) {
	remaining := MaxCalls
	var searchText []string
	return func(args []any) (any, error) {
		if len(args) != 2 {
			return nil, fault.New(diag.InvalidArgument, diag.CodeInvalidBridge)
		}
		q, ok := args[1].(string)
		if !ok || len(q) > 256 || remaining == 0 {
			return nil, fault.New(diag.ResourceExhausted, diag.CodeResourceLimit, "catalog lookup")
		}
		remaining--
		if args[0] == "describe" {
			for _, d := range defs {
				if d.Name == q {
					var count catalogCount
					writeHelp(&count, d)
					if count > MaxResultBytes {
						return nil, fault.New(diag.ResourceExhausted, diag.CodeResourceLimit, "tool description")
					}
					var b strings.Builder
					b.Grow(int(count))
					writeHelp(&b, d)
					return b.String(), nil
				}
			}
			return nil, fault.New(diag.InvalidArgument, diag.CodeUnknownTool, q)
		}
		terms := strings.Fields(strings.ToLower(q))
		matches := []string{}
		if len(terms) > 0 && searchText == nil {
			searchText = make([]string, len(defs))
			for i, d := range defs {
				searchText[i] = strings.ToLower(d.Name + " " + d.Description)
			}
		}
		for i, d := range defs {
			found := true
			for _, term := range terms {
				if !strings.Contains(searchText[i], term) {
					found = false
					break
				}
			}
			if found {
				matches = append(matches, d.Name)
			}
		}
		data, err := json.Marshal(matches)
		return string(data), err
	}
}
