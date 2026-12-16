// Purpose: Assemble the model-facing code tool and documented native function catalog.
// Pattern: Pure catalog projection.
// Usage: Agent requests expose this definition while the native catalog validates inner calls.
// Related: internal/tools/codemode/catalog_documentation.go, internal/tools/codemode/catalog_types.go, internal/tools/codemode/catalog_results.go.
package codemode

import (
	"fmt"
	"strings"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
)

// SizedDefinition reuses the exact byte count reserved by the caller.
func SizedDefinition(tools []toolapi.Definition, size int64) toolapi.Definition {
	var description strings.Builder
	description.Grow(int(size))
	writeDefinition(&description, tools)
	return definition(description.String())
}

// DelegationDefinition shares the direct tool schema already supplied to the model.
func DelegationDefinition() toolapi.Definition {
	return definition("Optional JS/TS calculation in an isolated function. Only tools.delegate is available. Use return await tools.delegate({tasks}) with the same inputs as delegate. One batch total.")
}

func definition(description string) toolapi.Definition {
	return toolapi.Definition{Name: Name, Description: description, Effect: policy.Command,
		Parameters: []toolapi.Parameter{{Name: "code", Description: fmt.Sprintf("JS/TS function body. Use return await tools.<name>({...}). Required, nonblank UTF-8 text; max %d UTF-8 bytes.", MaxCodeBytes), Kind: toolapi.Text, Required: true, MaxBytes: MaxCodeBytes}}}
}

func writeDefinition(description catalogWriter, tools []toolapi.Definition) {
	fmt.Fprintf(description, `Supply a JS/TS async function body without wrappers, fences or imports. No type checking. Tools are methods of the tools object, never global functions. Result fields are case-sensitive.

Call a known tool with return await tools.<name>({...}). Replace args in the examples with one argument object. Await every call. Independent calls may overlap. Failures reject with an Error carrying output. Check partial effects before retry. Cancellation and persistence failures stop execution.

catalog.search('keywords') returns path strings. Use catalog.describe(path) for inputs or await tools[path](args) for a selected path. Use await catalog.browse() for roots or await catalog.browse('tools') for all paths.

A defined JSON return (including null) gives return_status=value. For undefined, fallback.outputs contains successful tool outputs in completion order within %d KiB. Oversized values become {excerpt,truncated:true}. fallback.truncated signals omitted or shortened output. Do not replay completed operations.

ModelInput<T> marks observations delivered to the model with status needs_model. The code stops there. Issue skill reads and image requests alone, outside Promise.all, then inspect the observation before dependent work.

No filesystem, network, process, module loader or timers are exposed directly. Each code call has a fresh context, 64 MiB JS heap, 10 seconds of JS evaluation time, 256 host calls, 32 pending calls and 1 MiB returned JSON. Tool arguments are limited to 4 MiB and individual JSON tool results to 8 MiB.

Input rules: objects reject undeclared fields and null values. Strings are UTF-8 without NUL. Nonblank excludes whitespace-only text. Single-line text also rejects control, line/paragraph separator and bidirectional-control characters. Field limits share the total argument budget. Required fields must be supplied; optional fields may be omitted.

`, MaxFallbackBytes>>10)
	writeCatalogPrelude(description, tools)
	description.WriteString("declare const tools: {\n")
	for _, tool := range tools {
		writeEntry(description, tool, inlineHelp(tool))
	}
	description.WriteString("};")
}

func writeEntry(description catalogWriter, tool toolapi.Definition, detailed bool) {
	writeToolDocumentation(description, tool, detailed)
	if isIdentifier(tool.Name) {
		description.WriteString(tool.Name)
	} else {
		writeLiteral(description, tool.Name)
	}
	description.WriteString(": (args: ")
	if tool.Native && tool.ArgumentType != "" {
		description.WriteString(tool.ArgumentType)
	} else if tool.Native && tool.Name == "load_skill" {
		description.WriteString("{id: string; topic?: string; path?: never} | {path: string; id?: never; topic?: never}")
	} else {
		writeObjectType(description, tool.Parameters)
	}
	description.WriteString(") => Promise<")
	if tool.Native && tool.ResultType != "" {
		description.WriteString(tool.ResultType)
	} else {
		description.WriteString("unknown")
	}
	description.WriteString(">;\n")
}
