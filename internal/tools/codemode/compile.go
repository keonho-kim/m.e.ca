// Purpose: Check TypeScript against the current executable tool contracts and report source errors.
// Pattern: Code Mode compiler boundary.
// Usage: Program.Run obtains JavaScript only after successful compilation.
// Related: internal/tools/codemode/catalog.go, internal/tools/codemode/tscompiler/compile.go.
package codemode

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/tools/codemode/tscompiler"
)

// Include discoverable tools omitted from the prompt and the exact path aliases
// installed by the VM. Only trusted native types enter declarations as code.
func declarations(defs []tool.Definition) string {
	var out strings.Builder
	writeResultTypes(&out, defs)
	out.WriteString("\ntype MecaTools = {\n")
	for _, d := range defs {
		writeSignature(&out, d, primary(&d))
	}
	out.WriteString("};\ntype ToolPaths = {\n")
	for _, d := range defs {
		name := primary(&d).name
		writeLiteral(&out, Reference(name))
		out.WriteString(": MecaTools[")
		writeLiteral(&out, name)
		out.WriteString("];\n")
	}
	out.WriteString("} & Record<SearchKey, (...args: unknown[]) => Promise<unknown>>;\n")
	out.WriteString("type SearchKey = `tools.${string}` | `tools[${string}]`;\n")
	out.WriteString(`declare const catalog: {
 search(query?:string): SearchKey[];
 describe(path:string):string;
 browse():Promise<string[]>;
 browse(path:"tools", options?:{query?:string}):Promise<SearchKey[]>;
 browse(path:string, options?:Record<string,unknown>):Promise<unknown>;
};`)
	return out.String()
}

func compile(ctx context.Context, code string, defs []tool.Definition) (string, *Problem, error) {
	if len(code) > MaxCodeBytes || strings.TrimSpace(code) == "" || !utf8.ValidString(code) {
		return "", nil, fault.New(diag.InvalidArgument, diag.CodeInvalidInput, MaxCodeBytes)
	}
	r, err := tscompiler.Compile(ctx, code, declarations(defs))
	if err != nil {
		return "", nil, err
	}
	if r.JS != "" {
		return r.JS, nil, nil
	}
	p := &Problem{Phase: "preflight", Kind: "TypeError", Line: r.Line, Column: r.Column}
	message := r.Message
	switch {
	case r.Code >= 1000 && r.Code < 2000:
		p.Phase, p.Kind = "parse", "syntax"
		if r.Code == 1005 && sourceRune(code, p.Line, p.Column) == ':' {
			p.Correction = "Call tools.shell(command) with one string. Pass stdin as a second string only when needed."
			message = "Use positional arguments. For shell use tools.shell(command) or tools.shell(command, script). " + message
		} else if strings.ContainsRune(code, '`') && (r.Code == 1127 || r.Code == 1005 || r.Code == 1160 || r.Code == 1434) {
			p.Correction = "Avoid templates. Join double-quoted lines or serialize a data object with JSON.stringify."
			message = "Check nested backticks and interpolation. String.raw still ends at a backtick. Use quoted lines joined with '\\n' or JSON.stringify an object. " + message
		}
	case r.Code == 2304 || r.Code == 2552 || r.Code == 2591 || r.Code == 2584 || r.Code == 2593:
		p.Kind = "ReferenceError"
		if _, tail, ok := strings.Cut(message, "'"); ok {
			name, _, _ := strings.Cut(tail, "'")
			if hint := CallHint(defs, name); hint != "" {
				message += " Use " + hint + "."
			} else if name == "search" || name == "describe" || name == "browse" {
				message += " Use catalog." + name + "."
			}
		}
	case r.Code == 7006:
		p.Kind = "TypeError"
		p.Correction = "Use a typed collection or an explicitly typed loop instead of an untyped callback."
		message += " Give the parsed collection an explicit element type or annotate the callback parameter."
	case r.Code == 2345 || r.Code == 2554 || r.Code == 2353:
		p.Kind = "invalid_argument"
	}
	if r.Code != 0 {
		message = fmt.Sprintf("TS%d: %s", r.Code, message)
	}
	if p.Line > 0 {
		message = fmt.Sprintf("%d:%d %s", p.Line, p.Column, message)
	}
	if len(message) > MaxErrorBytes {
		message = strings.ToValidUTF8(message[:MaxErrorBytes], "")
	}
	return "", p, fault.New(diag.InvalidArgument, diag.CodePreflight, message)
}

// The bundled compiler reports one-based source coordinates in runes.
func sourceRune(code string, line, column int) rune {
	for row := range strings.SplitSeq(code, "\n") {
		line--
		if line != 0 {
			continue
		}
		for _, r := range row {
			column--
			if column == 0 {
				return r
			}
		}
		break
	}
	return 0
}
