// Purpose: Assemble the model-facing code tool and documented native function catalog.
// Pattern: Pure catalog projection.
// Usage: Agent requests expose this definition while the native catalog validates inner calls.
// Related: internal/tools/codemode/catalog_documentation.go, internal/tools/codemode/catalog_types.go, internal/agent/run/context.go.
package codemode

import (
	"fmt"
	"strings"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
)

func Definition(tools []toolapi.Definition) toolapi.Definition {
	var description strings.Builder
	writeDefinition(&description, tools)
	return toolapi.Definition{Name: Name, Description: description.String(), Effect: policy.Command,
		Parameters: []toolapi.Parameter{{Name: "code", Description: fmt.Sprintf("JavaScript or TypeScript function body using await tools.<name>(args) and return. Required, nonblank UTF-8 text; max %d UTF-8 bytes.", MaxCodeBytes), Kind: toolapi.Text, Required: true, MaxBytes: MaxCodeBytes}}}
}

func writeDefinition(description catalogWriter, tools []toolapi.Definition) {
	fmt.Fprintf(description, `Run a program when its execution contributes computation or host operations needed for the user's requested outcome. Deliberation and composing a conversational response happen outside this execution tool. Return computed or observed results, rather than routing an already-written response through code.

Supply a JavaScript or TypeScript async function body, without a function wrapper or Markdown fences. The tools object is already available; call its functions with the declared object arguments. These functions exist only inside codemode, not as separate model-facing tools. Declare TypeScript types inline; import and export are unavailable. TypeScript is transformed, not type-checked.

The normal model-facing result is the program's explicit return value. For a single operation, use return await tools.<name>({...}); for composed work, capture the results and return the facts needed for your next decision, including evidence for claims of success. Other host outputs remain in execution history.

A completed code call reports return_status=value for a defined JSON value, including explicit null. If it ends with undefined, return_status=undefined identifies the missing value and fallback.outputs supplies successful committed tool outputs in completion order, within a combined %d KiB JSON budget. Outputs that fit are preserved completely; oversized values become {excerpt,truncated:true} using the longest UTF-8 prefix that fits their encoded JSON budget. fallback.truncated means output was shortened or omitted. These are observed tool outputs, not the program's computed return value. Their operations already ran; do not rerun them just to recover a missing return. Return explicitly to select what enters model context.

Await every tool call. Independent calls may overlap; each committed result resumes its Promise without waiting for unrelated tools. Promise.all preserves input order and the host sequences conflicting effects. A skill instruction or image can end this code with status needs_model. Read that supplied input before writing a new code call for dependent work. Operations already completed at that boundary are not replayed.

Tool failures reject with an Error whose output contains the tool result. Cancellation and persistence failures stop execution and cannot be caught. Inspect completed and partial results before deciding whether a further operation is needed. Host operations execute directly after input, resource and current-target checks.

No filesystem, network, process, module loader or timers are exposed directly. Each code call has a fresh context, 64 MiB JS heap, 10 seconds of JS evaluation time, 256 host calls, 32 pending calls and 1 MiB returned JSON. Tool arguments are limited to 4 MiB and individual JSON tool results to 8 MiB.

Input rules: objects reject undeclared fields and null values. Strings are UTF-8 without NUL. Nonblank excludes whitespace-only text. Single-line text also rejects control, line/paragraph separator and bidirectional-control characters. Field limits share the total argument budget. Required fields must be supplied; optional fields may be omitted.

Available host functions (the input contracts below are checked by the host; results are JSON):
declare const tools: {
`, MaxFallbackBytes>>10)
	for _, tool := range tools {
		writeToolDocumentation(description, tool)
		writeFunctionName(description, tool.Name)
		description.WriteString("(args: ")
		writeObjectType(description, tool.Parameters)
		description.WriteString("): Promise<any>;\n")
	}
	description.WriteString("};")
}
