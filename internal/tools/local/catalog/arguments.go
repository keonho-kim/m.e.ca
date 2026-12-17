// Purpose: Parse complete local arguments under the catalog's execution acceptance rules.
// Pattern: Native tool input boundary.
// Usage: Executor preparation and parallel-wave classification call Parse.
// Related: internal/tools/local/catalog/catalog.go, internal/tools/local/catalog/reason.go, internal/agent/tool/arguments.go.
package catalog

import (
	"encoding/json"
	"reflect"
	"strings"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type Arguments struct {
	StartLine, EndLine int
	Server             string          `json:"server"`
	Params             json.RawMessage `json:"params"`
	Action             string          `json:"action"`
	URL                string          `json:"url"`
	Target             string          `json:"target"`
	Value              string          `json:"value"`
	Direction          string          `json:"direction"`
	View               string          `json:"view"`
	Selector           string          `json:"selector"`
	ResultID           string          `json:"result_id"`
	Width              int             `json:"width"`
	Height             int             `json:"height"`
	Pixels             int             `json:"pixels"`
	Depth              int             `json:"depth"`
	Revision           string          `json:"revision"`
	SkillID            string          `json:"id"`
	Topic              string          `json:"topic"`
	Cursor             string          `json:"cursor"`
	Offset             *int            `json:"offset,omitempty"`
	Limit              *int            `json:"limit,omitempty"`
	CommandID          string          `json:"command_id"`
	WaitSeconds        *int            `json:"wait_seconds,omitempty"`
	FormatPolicy       string          `json:"format_policy,omitempty"`
	Reason             string          `json:"reason"`
	Path               string          `json:"path"`
	Content            string          `json:"content"`
	OldText            string          `json:"old_text"`
	NewText            string          `json:"new_text"`
	Command            string          `json:"command"`
	Stdin              string          `json:"stdin"`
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
		case "start_line":
			input.StartLine = value.(int)
		case "end_line":
			input.EndLine = value.(int)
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
		case "skill":
			selector := value.(string)
			if strings.Contains(selector, "/") || selector == "SKILL.md" || selector == "." || selector == ".." || selector == "~" {
				input.Path = selector
			} else {
				input.SkillID = selector
			}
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
		case "format_policy":
			input.FormatPolicy = value.(string)
		case "reason":
			input.Reason = value.(string)
		case "path":
			input.Path = value.(string)
		case "content":
			input.Content = value.(string)
		case "old_text":
			input.OldText = value.(string)
		case "new_text":
			input.NewText = value.(string)
		case "stdin":
			input.Stdin = value.(string)
		case "command":
			input.Command = value.(string)
		default:
			return spec, Arguments{}, faults.Errorf(diagcatalog.ToolUnexpectedArgument, spec.Name, name)
		}
	}
	switch spec.Name {
	case "read_file":
		if values["start_line"] == 0 || values["end_line"] == 0 ||
			input.Offset != nil && input.StartLine != 0 || input.EndLine > 0 && input.EndLine < input.StartLine {
			return spec, input, faults.Errorf(diagcatalog.InvalidFileSelection)
		}
	case toolapi.BrowserAction:
		if (input.Action == "fill" || input.Action == "select") && values["value"] == nil {
			return spec, input, faults.Errorf(diagcatalog.ToolMissingArgument, "value")
		}
	}
	if input.Topic != "" && input.SkillID == "" {
		return spec, input, faults.Errorf(diagcatalog.CatalogTopicRequiresID)
	}
	if input.Reason == "" {
		switch call.Name {
		case "write_file", "edit_file":
			input.Reason = spec.Name + " " + input.Path
		case "execute_command":
			input.Reason = "Run project command"
		}
	}
	return spec, input, nil
}
