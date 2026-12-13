// Purpose: Tolerate bounded reason overflow while keeping model-facing guidance unchanged.
// Pattern: Private input-boundary policy.
// Usage: Parse validates local arguments once against immutable execution definitions.
// Related: internal/tools/local/catalog/catalog.go, internal/tools/local/catalog/arguments.go.
package catalog

import (
	"encoding/json"
	"errors"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

const acceptedReasonCharacters = 128

// These private definitions never enter a model request or external catalog.
var reasonValidationDefinitions = func() map[string]toolapi.Definition {
	definitions := make(map[string]toolapi.Definition)
	for _, spec := range catalog {
		for index, parameter := range spec.fields {
			if parameter.Name != "reason" || parameter.Kind != toolapi.SingleLineText {
				continue
			}
			definition := (toolapi.Definition{Name: spec.Name, Parameters: spec.fields}).Clone()
			definition.Parameters[index].Max = acceptedReasonCharacters
			definitions[spec.Name] = definition
		}
	}
	return definitions
}()

func validateLocalArguments(spec Specification, arguments json.RawMessage) (toolapi.Values, error) {
	advertised := toolapi.Definition{Name: spec.Name, Parameters: spec.fields}
	validation := advertised
	if definition, ok := reasonValidationDefinitions[spec.Name]; ok {
		validation = definition
	}
	values, err := toolapi.ValidateArguments(validation, arguments)
	var invalid *toolapi.ArgumentError
	if errors.As(err, &invalid) && invalid.Name == "reason" {
		// Only rejected reasons take this path. Accepted calls validate once and
		// preserve the full text; feedback repeats the model's 64-character rule.
		values, err = toolapi.ValidateArguments(advertised, arguments)
	}
	return values, err
}
