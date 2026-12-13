// Purpose: Parse complete local arguments under the catalog's execution acceptance rules.
// Pattern: Native tool input boundary.
// Usage: Executor preparation and parallel-wave classification call Parse.
// Related: internal/tools/local/catalog/catalog.go, internal/tools/local/catalog/reason.go, internal/agent/tool/arguments.go.
package catalog

import (
	"encoding/json"
	"reflect"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/tools/local/textedit"
)

type Arguments struct {
	Server       string          `json:"server"`
	Params       json.RawMessage `json:"params"`
	Action       string          `json:"action"`
	URL          string          `json:"url"`
	Target       string          `json:"target"`
	Value        string          `json:"value"`
	Direction    string          `json:"direction"`
	View         string          `json:"view"`
	Selector     string          `json:"selector"`
	ResultID     string          `json:"result_id"`
	Width        int             `json:"width"`
	Height       int             `json:"height"`
	Pixels       int             `json:"pixels"`
	Depth        int             `json:"depth"`
	Revision     string          `json:"revision"`
	SkillID      string          `json:"id"`
	Topic        string          `json:"topic"`
	Cursor       string          `json:"cursor"`
	Offset       *int            `json:"offset,omitempty"`
	Limit        *int            `json:"limit,omitempty"`
	CommandID    string          `json:"command_id"`
	WaitSeconds  *int            `json:"wait_seconds,omitempty"`
	Paths        []string        `json:"paths"`
	FormatPolicy string          `json:"format_policy,omitempty"`
	Reason       string          `json:"reason"`
	Path         string          `json:"path"`
	Content      string          `json:"content"`
	Edits        []textedit.Edit `json:"edits"`
	Command      string          `json:"command"`
}

func specification(name string) Specification {
	for _, candidate := range catalog {
		if candidate.Name == name {
			return candidate
		}
	}
	return Specification{}
}

// MatchesParameters reports whether a definition uses this catalog's advertised contract.
func MatchesParameters(definition toolapi.Definition) bool {
	spec := specification(definition.Name)
	return spec.Name != "" && reflect.DeepEqual(spec.fields, definition.Parameters)
}

func Parse(call toolapi.Call) (Specification, Arguments, error) {
	if err := call.CheckIdentity(); err != nil {
		return Specification{}, Arguments{}, err
	}
	spec := specification(call.Name)
	if spec.Name == "" {
		return spec, Arguments{}, faults.Errorf(diagcatalog.CatalogUnknownTool, call.Name)
	}
	values, err := validateLocalArguments(spec, call.Arguments)
	if err != nil {
		return spec, Arguments{}, err
	}
	var input Arguments
	for name, value := range values {
		switch name {
		case "server":
			input.Server = value.(string)
		case "params":
			input.Params = value.(json.RawMessage)
		case "action":
			input.Action = value.(string)
		case "url":
			input.URL = value.(string)
		case "target":
			input.Target = value.(string)
		case "value":
			input.Value = value.(string)
		case "direction":
			input.Direction = value.(string)
		case "view":
			input.View = value.(string)
		case "selector":
			input.Selector = value.(string)
		case "result_id":
			input.ResultID = value.(string)
		case "width":
			input.Width = value.(int)
		case "height":
			input.Height = value.(int)
		case "pixels":
			input.Pixels = value.(int)
		case "depth":
			input.Depth = value.(int)
		case "revision":
			input.Revision = value.(string)
		case "id":
			input.SkillID = value.(string)
		case "topic":
			input.Topic = value.(string)
		case "cursor":
			input.Cursor = value.(string)
		case "offset":
			n := value.(int)
			input.Offset = &n
		case "limit":
			n := value.(int)
			input.Limit = &n
		case "command_id":
			input.CommandID = value.(string)
		case "wait_seconds":
			n := value.(int)
			input.WaitSeconds = &n
		case "paths":
			input.Paths = value.([]string)
		case "format_policy":
			input.FormatPolicy = value.(string)
		case "reason":
			input.Reason = value.(string)
		case "path":
			input.Path = value.(string)
		case "content":
			input.Content = value.(string)
		case "edits":
			edits := value.([]toolapi.Values)
			input.Edits = make([]textedit.Edit, len(edits))
			for i, e := range edits {
				input.Edits[i] = textedit.Edit{OldText: e["old_text"].(string), NewText: e["new_text"].(string)}
			}
		case "command":
			input.Command = value.(string)
		default:
			return spec, Arguments{}, faults.Errorf(diagcatalog.ToolUnexpectedArgument, spec.Name, name)
		}
	}
	if input.Topic != "" && input.SkillID == "" {
		return spec, input, faults.Errorf(diagcatalog.CatalogTopicRequiresID)
	}
	return spec, input, nil
}
