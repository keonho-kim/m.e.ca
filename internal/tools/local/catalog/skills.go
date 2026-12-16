// Purpose: Declare metadata discovery, instruction reads and confined skill reference tools.
// Pattern: Declarative native tool contracts.
// Usage: The fixed local catalog includes these definitions in every execution mode.
// Related: internal/tools/local/skills.go, internal/skills/reader.go.
package catalog

import (
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
	"github.com/keonho-kim/meca/internal/skills"
)

func skillSpecifications() []Specification {
	id := toolapi.Parameter{Name: "id", Description: "Copy the supplied id, including its source prefix. A bare name uses project, MECA, shared priority. File paths belong in path.", Kind: toolapi.Text, MaxBytes: 512}
	return []Specification{
		{"list_skills", "Listing skills", "Discover additional skill metadata or refresh stale choices. Use next_cursor for more. Manual-only entries require a user #mention.", []toolapi.Parameter{
			{Name: "cursor", Description: "Empty for the first page; otherwise next_cursor from the previous page. Pages share one metadata snapshot; restart an expired listing with an empty cursor.", Kind: toolapi.Text, AllowEmpty: true, MaxBytes: 64},
			{Name: "limit", Description: "Page item limit, default 32, maximum 32.", Kind: toolapi.Integer, Max: 32},
		}, policy.Read},
		{"load_skill", "Reading skill", "Load a SKILL.md by id OR path. For a reference use tools.read_skill_file instead. Manual-only skills require a user #mention.", []toolapi.Parameter{id,
			{Name: "topic", Description: "1-3 keywords for a bundled engineering ID. Returns one strong reference or candidate paths.", Kind: toolapi.Text, MaxBytes: 256},
			{Name: "path", Description: "Skill directory or SKILL.md path, exclusive with id. Relative paths start at project_root; ~/ uses the execution account home.", Kind: toolapi.LiteralPath, MaxBytes: 4096},
		}, policy.Read},
		{"read_skill_file", "Reading skill reference", "Read a skill reference, script or asset. Resolve links from the containing document. Continue a positive next_offset with the same id, path and resource revision. Restart changed files at zero. Other binary files return metadata. Reading a script does not run it.", []toolapi.Parameter{
			{Name: id.Name, Description: id.Description, Kind: id.Kind, Required: true, MaxBytes: id.MaxBytes},
			{Name: "path", Description: "Relative reference path within the skill directory.", Kind: toolapi.LiteralPath, Required: true, MaxBytes: 4096},
			{Name: "offset", Description: "Byte offset, default zero; use next_offset and revision to continue the same file version.", Kind: toolapi.Integer, Max: skills.MaxResourceFileBytes},
			{Name: "revision", Description: "Copy the revision returned by tools.read_skill_file's first page, not tools.load_skill's document revision. Required when offset is nonzero; omit when restarting at zero.", Kind: toolapi.Text, MaxBytes: 64},
			{Name: "limit", Description: "Maximum text bytes, default and maximum 65536.", Kind: toolapi.Integer, Max: skills.MaxResourceBytes},
		}, policy.Read},
	}
}
