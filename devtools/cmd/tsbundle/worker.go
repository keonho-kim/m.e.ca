//go:build ignore

// Purpose: Type-check one isolated Code Mode program with Microsoft's TypeScript 7 compiler.
// Pattern: Single-request compiler process with a memory-only filesystem.
// Usage: tsbundle builds this entry point in a private copy of the pinned TypeScript module.
// Related: devtools/cmd/tsbundle/main.go, internal/tools/codemode/tscompiler/compile.go.
package main

import (
	"context"
	"encoding/json"
	"os"
	"runtime/debug"
	"strings"
	"unicode/utf8"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/astnav"
	"github.com/microsoft/TypeScript/tsc/internal/bundled"
	"github.com/microsoft/TypeScript/tsc/internal/compiler"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/scanner"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

type response struct {
	JS, Message  string `json:",omitempty"`
	Code         int32  `json:",omitempty"`
	Line, Column int    `json:",omitempty"`
}

func main() {
	debug.SetMaxStack(16 << 20)
	var request struct{ Code, Types string }
	if err := json.NewDecoder(os.Stdin).Decode(&request); err != nil {
		os.Exit(2)
	}
	if err := json.NewEncoder(os.Stdout).Encode(compile(request.Code, request.Types)); err != nil {
		os.Exit(2)
	}
}

const source = "/task.ts"

func compile(code, types string) response {
	ctx := context.Background()
	files := vfstest.FromMap(map[string]string{
		source:      "async function __meca(tools: MecaTools & ToolPaths) {\n" + code + "\n}",
		"/api.d.ts": types,
	}, true)
	host := compiler.NewCompilerHost("/", bundled.WrapFS(files), bundled.LibPath(), nil, nil)
	options := &core.CompilerOptions{
		Target: core.ScriptTargetES2022, Module: core.ModuleKindES2022,
		ModuleDetection: core.ModuleDetectionKindLegacy, Lib: []string{"lib.es2022.d.ts"}, Types: []string{},
		Strict: core.TSTrue, NoResolve: core.TSTrue, ErasableSyntaxOnly: core.TSTrue,
		SingleThreaded: core.TSTrue, UseUnknownInCatchVariables: core.TSFalse,
		// Keep checking the generated API and the task. The bundled ES declarations are immutable.
		SkipDefaultLibCheck: core.TSTrue,
	}
	p := compiler.NewProgram(compiler.ProgramOptions{
		Config: &tsoptions.ParsedCommandLine{ParsedConfig: &core.ParsedOptions{
			FileNames: []string{"/api.d.ts", source}, CompilerOptions: options,
		}}, Host: host,
	})
	task := p.GetSourceFile(source)
	if errs := p.GetSyntacticDiagnostics(ctx, nil); len(errs) > 0 {
		return diagnostic(errs[0], code)
	}
	if task == nil || len(task.Statements.Nodes) != 1 || task.Statements.Nodes[0].Kind != ast.KindFunctionDeclaration || len(task.CommentDirectives) > 0 {
		return response{Message: "Send only the function body without TypeScript suppression directives."}
	}
	if errs := p.GetProgramDiagnostics(); len(errs) > 0 {
		return diagnostic(errs[0], code)
	}
	if errs := p.GetGlobalDiagnostics(ctx); len(errs) > 0 {
		return diagnostic(errs[0], code)
	}
	if errs := p.GetSemanticDiagnostics(ctx, nil); len(errs) > 0 {
		return diagnostic(errs[0], code)
	}
	var js string
	result := p.Emit(ctx, compiler.EmitOptions{WriteFile: func(name, text string, _ *compiler.WriteFileData) error {
		if name == "/task.js" {
			js = text
		}
		return nil
	}})
	if len(result.Diagnostics) > 0 {
		return diagnostic(result.Diagnostics[0], code)
	}
	if result.EmitSkipped || js == "" {
		return response{Message: "No JavaScript was emitted."}
	}
	return response{JS: js + "\n__meca"}
}

func diagnostic(d *ast.Diagnostic, code string) response {
	r := response{Code: d.Code(), Message: d.String()}
	if f := d.File(); f != nil && f.FileName() == source {
		pos := min(d.Pos(), len(f.Text()))
		if d.Code() == 1160 || d.Code() == 1002 {
			if token := astnav.FindPrecedingToken(f, pos); token != nil && ast.IsUnterminatedLiteral(token) {
				pos = scanner.GetTokenPosOfNode(token, f, false)
			}
		}
		prefix := f.Text()[:pos]
		r.Line = strings.Count(prefix, "\n")
		r.Column = utf8.RuneCountInString(prefix[strings.LastIndexByte(prefix, '\n')+1:]) + 1
		if r.Line > 1+strings.Count(code, "\n") {
			r.Line, r.Column = 0, 0
		}
	}
	return r
}
