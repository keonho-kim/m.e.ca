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

// Catalog describes the functions available to this model decision.
type Catalog struct {
	Tools []toolapi.Definition
}

// SizedDefinition reuses the exact byte count reserved by the caller.
func (c Catalog) SizedDefinition(size int64) toolapi.Definition {
	var description strings.Builder
	description.Grow(int(size))
	c.writeDefinition(&description)
	params := []toolapi.Parameter{{Name: "code", Description: "TypeScript async function body.", Kind: toolapi.Text, Required: true, MaxBytes: MaxCodeBytes}}
	return toolapi.Definition{Name: Name, Description: description.String(), Effect: policy.Command, Parameters: params}
}

func (c Catalog) writeDefinition(description catalogWriter) {
	tools := c.Tools
	fmt.Fprintf(description, `Call codemode at most once per response. Send only a TypeScript function body. No imports, wrappers, fences or type suppression. Type errors stop execution before any tool runs.

Always call tools.<name>(...) with the declared arguments. No global tool functions. Fields without ? are required. Await every call. Use Promise.all or Promise.allSettled only for independent operations in the same script. Return results. No console. Check error.output, last_tool_failure and partial effects before retrying. Cancellation and persistence failures stop execution.

catalog.search('keywords') returns paths. Use catalog.describe(path) for inputs or call tools[path](...args) with the declared arguments. Narrow dynamic results before reading fields. await catalog.browse() lists roots.

A defined JSON return (including null) gives return_status=value. For undefined, fallback.outputs contains successful tool outputs in completion order within %d KiB. Oversized values become {excerpt,truncated:true}. fallback.truncated signals omitted or shortened output. Do not replay completed operations.

Skill reads return documents directly. Images and pending waits pause execution (needs_model). Review observations and fallback.outputs before continuing.

No direct filesystem, network, process or module loader. No timers (setTimeout, setInterval) or sleep. Use tools.wait_command only with your own pending command_id. Each code call has a fresh context, 64 MiB JS heap, 10 seconds of JS evaluation time, 256 host calls, 32 pending calls and 1 MiB returned JSON. Tool arguments are limited to 4 MiB and individual JSON tool results to 8 MiB.

Input rules: objects reject undeclared fields and null values. Strings are UTF-8 without NUL. Nonblank excludes whitespace-only text. Single-line text also rejects control, line/paragraph separator and bidirectional-control characters. Field limits share the total argument budget. Required fields must be supplied; optional fields may be omitted.

`, MaxFallbackBytes>>10)
	writeResultTypes(description, tools)
	description.WriteString("declare const tools: {\n")
	for i := range tools {
		// The live team overview already covers routine roster and history reads.
		if tools[i].Native && (tools[i].Name == "list_team_members" || tools[i].Name == "read_team_messages") {
			continue
		}
		f := primary(&tools[i])
		writeEntry(description, tools[i], f, inlineHelp(tools[i]))
	}
	description.WriteString("};")
}

func writeEntry(description catalogWriter, tool toolapi.Definition, f binding, detailed bool) {
	if len(f.keys) > 0 {
		writeFunctionHelp(description, f)
	} else {
		writeToolDocumentation(description, tool, detailed)
	}
	writeSignature(description, tool, f)
}

func writeSignature(description catalogWriter, tool toolapi.Definition, f binding) {
	if isIdentifier(f.name) {
		description.WriteString(f.name)
	} else {
		writeLiteral(description, f.name)
	}
	description.WriteString(": (")
	if len(f.keys) > 0 {
		description.WriteString(f.arguments)
	} else {
		description.WriteString("args")
		if len(tool.Parameters) == 0 || tool.Native && tool.Name == "list_skills" {
			description.WriteByte('?')
		}
		description.WriteString(": ")
		if tool.Native && tool.ArgumentType != "" {
			description.WriteString(tool.ArgumentType)
		} else {
			writeObjectType(description, tool.Parameters)
		}
	}
	description.WriteString(") => Promise<")
	if tool.Native && tool.ResultType != "" {
		description.WriteString(tool.ResultType)
	} else {
		description.WriteString("unknown")
	}
	description.WriteString(">;\n")
}

func writeResultTypes(out catalogWriter, tools []toolapi.Definition) {
	for _, tool := range tools {
		if tool.Native && tool.ResultDeclaration != "" {
			out.WriteString(tool.ResultDeclaration)
			return
		}
	}
}
