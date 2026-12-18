// Purpose: Define positional calls over the current local workspace tools.
// Pattern: Model-facing signature projection.
// Usage: The VM, catalog and TypeScript declarations share these bindings.
// Related: internal/tools/codemode/bridge.go, internal/tools/codemode/compile.go.
package codemode

import "github.com/keonho-kim/meca/internal/agent/tool"

// A workspace operation has one public path and one argument list.
type binding struct {
	name, arguments, help string
	keys                  []string
}

func (f binding) allowsOptions() bool {
	return f.name == "list" || f.name == "read" || f.name == "write" || f.name == "read_skill_file"
}

var workspace = map[string]binding{
	"load_skill":       {"load_skill", "skill:string, topic?:string", "Use a supplied ID or ./path. An optional topic selects a reference for a bundled skill.", []string{"skill", "topic"}},
	"read_skill_file":  {"read_skill_file", "id:string, path:string, options?:{offset?:number;revision?:string;limit?:number}", "Read a relative path using the loaded skill ID. Continue with next_offset and the file revision.", []string{"id", "path"}},
	"read_file":        {"read", "path:string, options?:{start_line?:number;end_line?:number;offset?:number;revision?:string}", "Read UTF-8. Result.path keeps the input path. Lines start at 1. Continue with offset and revision.", []string{"path"}},
	"list_directory":   {"list", "path?:string, options?:{offset?:number;limit?:number;revision?:string}", "Use tools.list() for the project root, tools.list(path) for a directory. Read result.entries.", []string{"path"}},
	"write_file":       {"write", `path:string, content:string, options?:{revision?:string;format_policy?:"preserve"|"literal"}`, "Write a whole UTF-8 file. Inspect before overwriting.", []string{"path", "content"}},
	"edit_file":        {"edit", "path:string, oldText:string, newText:string", "Take one unique oldText slice from (await tools.read(path)).content. Empty newText deletes it. Edit the same file sequentially.", []string{"path", "old_text", "new_text"}},
	"create_directory": {"create_directory", "path:string", "Create one directory and any missing parents.", []string{"path"}},
	"execute_command":  {"shell", "command:string, stdin?:string", "Run a POSIX command. Pass scripts as the second string, e.g. tools.shell('python3 -', script). Use $MECA_SCRATCH for temporary files. Check exit_code and stderr. Wait for pending commands with tools.wait_command.", []string{"command", "stdin"}},
}

func primary(d *tool.Definition) binding {
	if d.Native {
		if f, ok := workspace[d.Name]; ok {
			return f
		}
	}
	return binding{name: d.Name}
}

func writeFunctionHelp(out catalogWriter, f binding) {
	out.WriteString("/** await ")
	out.WriteString(Reference(f.name))
	out.WriteString("(...) — ")
	out.WriteString(f.help)
	out.WriteString(" */\n")
}

func (f binding) signature() string {
	if f.arguments != "" {
		return Reference(f.name) + "(" + f.arguments + ")"
	}
	return Reference(f.name) + "({...})"
}

// CallHint corrects bare names and internal host names without making them callable.
func CallHint(defs []tool.Definition, name string) string {
	for i := range defs {
		f := primary(&defs[i])
		if name == f.name || name == defs[i].Name {
			return f.signature()
		}
	}
	return ""
}

// DescribeArguments identifies the public function rather than the internal operation.
func DescribeArguments(d *tool.Definition, invalid *tool.ArgumentError) {
	prefix := Reference(primary(d).name) + "(...) "
	for i := range invalid.Issues {
		issue := &invalid.Issues[i]
		if d.Native && d.Name == "edit_file" {
			switch issue.Field {
			case "new_text":
				issue.Field = "newText"
			case "old_text":
				issue.Field = "oldText"
			}
		}
		issue.Field = prefix + issue.Field
	}
}

// Exposes reports whether a native operation already owns an app tool name.
func Exposes(d tool.Definition, name string) bool {
	return primary(&d).name == name
}
