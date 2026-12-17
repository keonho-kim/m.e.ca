// Purpose: Define the native local result shapes exposed to the model.
// Pattern: Catalog-owned output contracts.
// Usage: Definitions attaches these types to the corresponding tool inputs.
// Related: internal/tools/local/catalog/catalog.go, internal/tools/codemode/catalog.go.
package catalog

import toolapi "github.com/keonho-kim/meca/internal/agent/tool"

const commandDeclaration = `type CommandResult = {command_id:string; stdout:string; stderr:string; stdout_path:string; stderr_path:string} & ({status:"exited"|"interrupted"|"timeout"|"execution_failed"; exit_code:number; started:boolean; truncated:boolean; stdout_captured_bytes:number; stderr_captured_bytes:number} | {status:"waiting"|"running"|"finalizing"; exit_code?:never; elapsed_millis:number; last_output_millis:number|null; next:string; output_pending?:boolean});
`

func resultType(name string) string {
	const metadata = "{id:string; name:string; description:string; source:string; manual_only?:boolean; compatibility?:string; warnings?:string[]}"
	switch name {
	case "read_file":
		return `{path:string;status:"ok"|"missing"|"binary"|"pending"|"changed"|"not_file";size:number;content:string;revision?:string;next_offset?:number;owner?:string;work_ref?:number}`
	case "list_directory":
		return `{status:"ok"|"missing";entries:{name:string;directory:boolean}[];revision?:string;next_offset?:number}`
	case "mcp":
		return "{id:string;name:string;scope:string}[] | {tools?:unknown[];alternatives?:unknown[];partialMatch?:boolean;narrowQuery?:boolean;resources?:unknown[];prompts?:unknown[];nextCursor?:string;content?:unknown[];isError?:boolean;[key:string]:unknown}"
	case "list_skills":
		return "{items:" + metadata + "[]; next_cursor?:string; diagnostics?:{ID:string; Message:string}[]; diagnostics_truncated?:boolean}"
	case "load_skill":
		return metadata + " & {body:string; revision:string; reference?:{path:string; revision:string; text:string}; candidates?:string[]}"
	case "read_skill_file":
		return "{media_type:string; revision:string; text?:string; binary?:boolean; offset:number; next_offset:number; total_bytes:number}"
	case "execute_command", "wait_command", "cancel_command":
		return "CommandResult"
	case "list_command_runs":
		return "{runs:{command_id:string; command:string; status:string; exit_code?:number; elapsed_millis:number; last_output_millis:number|null}[]|null}"
	case "view_image":
		return "void"
	case "create_directory":
		return "{action:string; changed:boolean; path:string; created:string[]|null}"
	case "write_file", "edit_file":
		return "{action:string; path:string; changed:boolean; size_bytes:number; lines?:{OldStartLine:number; OldEndLine:number; NewStartLine:number; NewEndLine:number; Removed:boolean}[]}"
	case toolapi.BrowserAction, toolapi.BrowserInspect:
		return "{url?:string; text?:string; reused?:boolean; result_id?:string; revision?:string; offset?:number; next_offset?:number; total_bytes?:number; untrusted?:boolean; unchanged?:boolean}"
	case toolapi.WebFetch:
		return "{text:string; untrusted:boolean; url?:string; title?:string; result_id?:string; revision?:string; offset?:number; next_offset?:number; total_bytes?:number}"

	}
	return "unknown"
}
