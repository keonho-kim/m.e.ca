// Purpose: Own native tool descriptions, input schemas and effects in one immutable catalog.
// Pattern: Declarative tool contracts.
// Usage: Definitions supplies copied schemas; Parse validates against private originals.
// Related: internal/tools/local/catalog/arguments.go, internal/tools/local/catalog/edit_schema.go, internal/tools/local/process/registry.go.
package catalog

import (
	"fmt"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/tools/local/process"
)

type Specification struct {
	Name, Label, description string
	fields                   []toolapi.Parameter
	Effect                   policy.Effect
}

func filePath() toolapi.Parameter {
	return toolapi.Parameter{Name: "path", Description: "Absolute path or path relative to project_root. Shell cd does not change this base.", Kind: toolapi.LiteralPath, Required: true, MaxBytes: 4096}
}
func textField(name, description string, empty bool) toolapi.Parameter {
	return toolapi.Parameter{Name: name, Description: description, Kind: toolapi.Text, Required: true, AllowEmpty: empty, MaxBytes: toolapi.MaxArgumentsBytes}
}

func actionReason() toolapi.Parameter {
	return toolapi.Parameter{
		Name: "reason", Kind: toolapi.SingleLineText, Max: 64,
		Description: "Short purpose first. On retry, explain what changed.",
	}
}

// The private catalog is immutable after package initialization.
var (
	commandCapacityDescription = fmt.Sprintf("Each agent may own up to %d active commands, including path waits, execution and output finalization. ", process.MaxActive)
	catalog                    = buildSpecifications()
)

func buildSpecifications() []Specification {
	specs := []Specification{
		{"view_image", "Viewing image", "View the pixels of a local raster image with the current vision model. Supports PNG/APNG, JPEG/JPG, WebP, GIF, BMP and TIFF by file content. Animated images and multipage TIFF use a representative first frame/page, not the complete animation. Sends the snapshot to the next turn. Paths are absolute or relative to project_root; shell cd does not change the base. This tool does not modify files.", []toolapi.Parameter{filePath()}, policy.Read},

		{"create_directory", "Creating", "Create one directory and missing parents. An existing directory succeeds without changes.", []toolapi.Parameter{filePath()}, policy.Change},
		{"write_file", "Writing", "Create a UTF-8 file or replace its entire content; missing parents are created. Inspect an existing file before replacing it. Empty content creates or empties the file. Returns the applied change and file size. Use tools.edit for one replacement.", []toolapi.Parameter{actionReason(), filePath(), textField("content", "Complete UTF-8 file text.", true), fileRevision(), toolapi.Parameter{Name: "format_policy", Description: "Default preserve: retain existing EOF/newline format, adding a missing final terminator. literal permits intentional format changes and preserves supplied bytes. Empty/new files use supplied content.", Kind: toolapi.Text, MaxBytes: 8, Values: []string{"preserve", "literal"}}}, policy.Change},
		editSpecification(),
		{"execute_command", "Running", CommandDescription("Independent commands in the same tool batch may run together."), []toolapi.Parameter{actionReason(), textField("command", "Complete POSIX shell command. Quote literal paths. This call starts in project_root; a previous call's cd has no effect.", false), {Name: "stdin", Kind: toolapi.Text, AllowEmpty: true, MaxBytes: toolapi.MaxArgumentsBytes, Description: "Text to send to standard input."}}, policy.Command},
	}
	specs = append(specs, inspectionSpecifications()...)
	specs = append(specs, commandSpecifications()...)
	specs = append(specs, skillSpecifications()...)
	specs = append(specs, mcpSpecification())
	specs = append(specs, browserSpecifications()...)
	return specs
}

// AvailableDefinitions copies the tool schema for the configured runtime.
func AvailableDefinitions(browser, webFetch bool, servers string) []toolapi.Definition {
	out := make([]toolapi.Definition, 0, len(catalog))
	for _, spec := range catalog {
		if servers == "" && spec.Name == "mcp" {
			continue
		}
		if !browser && (spec.Name == toolapi.BrowserAction || spec.Name == toolapi.BrowserInspect) {
			continue
		}
		if !webFetch && spec.Name == toolapi.WebFetch {
			continue
		}
		d := toolapi.Definition{Native: true, Name: spec.Name, Description: spec.description, Parameters: spec.fields, Effect: spec.Effect, ResultType: resultType(spec.Name)}
		switch spec.Name {
		case toolapi.BrowserAction:
			d.ArgumentType = browserActions
		case toolapi.BrowserInspect:
			d.ArgumentType = browserViews
		case toolapi.WebFetch:
			d.ArgumentType = "{url:string;limit?:number}|" + nextPage
		case "mcp":
			d.ArgumentType = modelArguments

			d.Description = "Enabled MCP servers: " + servers + ". " + d.Description
		}
		if d.ResultType == "CommandResult" {
			d.ResultDeclaration = commandDeclaration
		}
		out = append(out, d.Clone())
	}
	return out
}

// CommandDescription keeps the common shell contract separate from mode scheduling.
func CommandDescription(scheduling string) string {
	return "Run a POSIX shell command in project_root with the inherited host environment. Prefer tools.read and tools.list for inspection. Use this for builds, tests and other host operations. cd applies to this call only. " +
		"Keep outputs and scratch files in project_root unless the user explicitly requests another destination. Pass scripts via stdin. For scratch files use dir=$(mktemp -d ./check.XXXXXXXX) || exit 1. Clean up only files you created and use rmdir on the empty directory. Avoid fixed scratch names, /tmp, /var/tmp and $TMPDIR. " +
		"All commands execute directly without user approval or a command-policy filter. The host operating system supplies filesystem access and privileges. Prefer file tools for precise edits and diff previews. " +
		"Guard optional reads with if [ -f file ]; then cat file; fi. Redirecting stderr leaves the exit code unchanged. Chain required steps with &&. A pipeline reports its last command, so run tests directly. grep/rg exit 1 means no matches. " +
		"Waits up to 30 seconds, returning early on completion. Pending work returns command_id, waiting/running/finalizing status and guidance for tools.wait_command, tools.list_command_runs or tools.cancel_command; observation expiry does not stop it. Live output can report output_pending while being prepared. " +
		commandCapacityDescription + scheduling + " Await prerequisites and avoid overlapping effects. " + commandResultDescription +
		"Failures or cancellation can leave partial effects; inspect current state before retrying."
}
