// Purpose: Identify independent local reads and declare file and directory inspection arguments.
// Pattern: Tool schema.
// Usage: buildSpecifications includes these operations in the local catalog.
// Related: internal/tools/local/inspection.go, internal/tools/local/prepare.go.
package catalog

import (
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/policy"
)

// ParallelRead excludes browser sessions and the image decoder, which have
// separate admission rules. Unknown tools must use their owning executor.
func ParallelRead(name string) bool {
	spec := specification(name)
	return spec.Name != "" && spec.Effect == policy.Read && name != "view_image" && !tool.IsBrowserTool(name)
}

func fileRevision() tool.Parameter {
	return tool.Parameter{Name: "revision", Kind: tool.Text, MaxBytes: 64, Description: "Revision returned by the preceding read. Rejects changed targets."}
}

func inspectionSpecifications() []Specification {
	path := filePath()
	path.Required, path.AllowEmpty = false, true
	number := func(name string, min, max int) tool.Parameter {
		return tool.Parameter{Name: name, Kind: tool.Integer, Min: min, Max: max}
	}
	return []Specification{
		{"read_file", "Reading", "Read one UTF-8 file by path. Use start_line (1-based) or offset, never both. Continue with next_offset as offset and revision.", []tool.Parameter{
			filePath(), number("offset", 0, 1<<53-1), number("start_line", 1, 1<<31-1), number("end_line", 1, 1<<31-1), fileRevision(),
		}, policy.Read},
		{"list_directory", "Listing", "List project entries, an omitted or empty path selects the project root. Continue with next_offset as offset and revision.", []tool.Parameter{path, number("offset", 0, 100000), number("limit", 0, 1000), fileRevision()}, policy.Read},
	}
}
