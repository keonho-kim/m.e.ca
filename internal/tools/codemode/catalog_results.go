// Purpose: Render shared native type declarations and model input guidance.
// Pattern: Pure catalog projection.
// Usage: The sizing pass and the model-facing description use the same declarations.
// Related: internal/tools/codemode/catalog.go, internal/tools/local/catalog/catalog.go, internal/tools/team/coordination.go.
package codemode

import toolapi "github.com/keonho-kim/meca/internal/agent/tool"

const modelInputDeclaration = "type ModelInput<T> = never; // T goes to the next model decision.\n"

func writeCatalogPrelude(out catalogWriter, tools []toolapi.Definition) {
	var skills, shell bool
	var declaration string
	for _, tool := range tools {
		if !tool.Native {
			continue
		}
		if tool.ResultDeclaration != "" {
			declaration = tool.ResultDeclaration
		}
		switch tool.Name {
		case "load_skill":
			skills = true
		case "execute_command":
			shell = true
		}
	}
	if skills {
		out.WriteString(`Skill by ID: await tools.load_skill({id, topic}) with 1-3 technical keywords. Use an attached reference directly.
Skill by path only: await tools.load_skill({path})
Additional guide: await tools.read_skill_file({id, path}) with the exact candidate or linked path.
More choices: return await tools.list_skills({})
`)
		if shell {
			out.WriteString("Use skill readers for project and installed skills. Reserve tools.execute_command for ordinary files and commands.\n")
		}
	}
	out.WriteString(modelInputDeclaration)
	out.WriteString(declaration)
}
