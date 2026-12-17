// Purpose: Parse team-only native arguments against the private immutable schemas.
// Pattern: Input boundary.
// Usage: The cooperative executor dispatches validated Arguments to membership and history operations.
// Related: internal/tools/team/catalog/catalog.go, internal/tools/team/coordination.go.
package catalog

import (
	"encoding/json"

	"github.com/keonho-kim/meca/internal/agent/team/source"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type Arguments struct {
	WaitMember  string              `json:"member"`
	Path        string              `json:"path"`
	DependsOn   []int64             `json:"depends_on"`
	Finish      string              `json:"status"`
	Message     string              `json:"message"`
	Member      string              `json:"member_name"`
	Domain      string              `json:"domain"`
	WorkRef     int64               `json:"work_ref"`
	Domains     []source.WorkDomain `json:"domains"`
	AfterMember string              `json:"after_member"`
	Summary     string              `json:"summary"`
	Contract    string              `json:"contract"`
	Mentions    []string            `json:"mentions"`
	ReplyTo     int64               `json:"reply_to"`
	Paths       []string            `json:"paths"`
	After       int64               `json:"after"`
}

func Parse(call toolapi.Call) (Arguments, error) {
	spec, ok := definition(call.Name)
	if !ok {
		return Arguments{}, faults.Errorf(diagcatalog.CatalogUnknownCooperativeTool)
	}
	values, err := toolapi.ValidateArguments(spec, call.Arguments)
	if err != nil {
		return Arguments{}, err
	}
	var input Arguments
	err = json.Unmarshal(call.Arguments, &input)
	if err == nil && call.Name == "wait" {
		if len(values) != 1 || (input.WorkRef <= 0 && input.WaitMember == "" && input.Path == "") {
			return Arguments{}, faults.Errorf(diagcatalog.InvalidWaitSelector)
		}
	}
	return input, err
}
