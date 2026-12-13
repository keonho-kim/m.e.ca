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
	return toolapi.Definition{Name: Name, Description: description.String(), Effect: policy.Command,
		Parameters: []toolapi.Parameter{{Name: "code", Description: fmt.Sprintf("JavaScript or TypeScript function body using await tools.<name>(args) and return. Required, nonblank UTF-8 text; max %d UTF-8 bytes.", MaxCodeBytes), Kind: toolapi.Text, Required: true, MaxBytes: MaxCodeBytes}}}
}

func writeDefinition(description catalogWriter, tools []toolapi.Definition) {
	fmt.Fprintf(description, `Supply a JS/TS async function body without wrappers, fences or imports. No type checking. Call tools.* here only. Use known tools directly. For unfamiliar inputs return catalog.describe('name'); find local tools with catalog.search('keywords'). Result fields are case-sensitive.

Await every call. Use return await tools.<name>({...}). Independent calls may overlap. Failures reject with an Error carrying output. Check partial effects before retry. Cancellation and persistence failures stop execution.

A defined JSON return (including null) gives return_status=value. For undefined, fallback.outputs contains successful tool outputs in completion order within %d KiB. Oversized values become {excerpt,truncated:true}. fallback.truncated signals omitted or shortened output. Do not replay completed operations.

ModelInput<T> marks observations delivered to the model with status needs_model. The code stops there. Issue skill reads and image requests alone, outside Promise.all, then inspect the observation before dependent work.

No filesystem, network, process, module loader or timers are exposed directly. Each code call has a fresh context, 64 MiB JS heap, 10 seconds of JS evaluation time, 256 host calls, 32 pending calls and 1 MiB returned JSON. Tool arguments are limited to 4 MiB and individual JSON tool results to 8 MiB.

Input rules: objects reject undeclared fields and null values. Strings are UTF-8 without NUL. Nonblank excludes whitespace-only text. Single-line text also rejects control, line/paragraph separator and bidirectional-control characters. Field limits share the total argument budget. Required fields must be supplied; optional fields may be omitted.

`, MaxFallbackBytes>>10)
	writeCatalogPrelude(description, tools)
	description.WriteString("declare const tools: {\n")
	for _, tool := range tools {
		if inlineHelp(tool) {
			writeToolDocumentation(description, tool)
		} else {
			description.WriteString("/** ")
			description.WriteString(summary(tool))
			description.WriteString(" */\n")
		}
		writeSignature(description, tool)
	}
	description.WriteString("};")
}

func writeSignature(description catalogWriter, tool toolapi.Definition) {
	writeFunctionName(description, tool.Name)
	description.WriteString("(args: ")
	if tool.Native && tool.ArgumentType != "" {
		description.WriteString(tool.ArgumentType)
	} else if tool.Native && tool.Name == "load_skill" {
		description.WriteString("{id: string; topic?: string; path?: never} | {path: string; id?: never; topic?: never}")
	} else {
		writeObjectType(description, tool.Parameters)
	}
	description.WriteString("): Promise<")
	if tool.Native && tool.ResultType != "" {
		description.WriteString(tool.ResultType)
	} else {
		description.WriteString("unknown")
	}
	description.WriteString(">;\n")
}
