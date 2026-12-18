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
	return []Specification{
		{"list_skills", "Listing skills", "List available skills. Follow next_cursor for more.", []toolapi.Parameter{
			{Name: "cursor", Description: "The previous next_cursor. Omit to start.", Kind: toolapi.Text, AllowEmpty: true, MaxBytes: 64},
			{Name: "limit", Description: "Page size, default 32.", Kind: toolapi.Integer, Min: 1, Max: 32},
		}, policy.Read},
		{"load_skill", "Reading skill", "Load a skill by ID or path. Manual-only skills require a user #mention.", []toolapi.Parameter{
			{Name: "skill", Description: "Skill ID, name, or path such as ./guide/SKILL.md.", Kind: toolapi.LiteralPath, Required: true, MaxBytes: 4096},
			{Name: "topic", Description: "Optional engineering keywords for a bundled ID.", Kind: toolapi.Text, MaxBytes: 256},
		}, policy.Read},
		{"read_skill_file", "Reading skill reference", "Read one resource relative to the skill directory.", []toolapi.Parameter{
			{Name: "id", Description: "Loaded skill ID.", Kind: toolapi.Text, Required: true, MaxBytes: 512},
			{Name: "path", Description: "Resource path within the skill.", Kind: toolapi.LiteralPath, Required: true, MaxBytes: 4096},
			{Name: "offset", Description: "Previous next_offset.", Kind: toolapi.Integer, Max: skills.MaxResourceFileBytes},
			{Name: "revision", Description: "Resource revision for continuation.", Kind: toolapi.Text, MaxBytes: 64},
			{Name: "limit", Description: "Page size in bytes.", Kind: toolapi.Integer, Min: 1, Max: skills.MaxResourceBytes},
		}, policy.Read},
	}
}
