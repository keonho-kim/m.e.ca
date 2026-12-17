// Purpose: Validate native candidates without side effects before scheduling a batch.
// Pattern: Pure input boundary.
// Usage: Single and multi-call dispatch share this validation contract.
// Related: internal/agent/run/codemode.go, internal/agent/run/batch.go.
package run

import (
	"errors"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type validatedCall struct {
	call       toolapi.Call
	definition toolapi.Definition
}

func toolDefinition(tools []toolapi.Definition, name string) *toolapi.Definition {
	for i := range tools {
		if tools[i].Name == name {
			return &tools[i]
		}
	}
	return nil
}

func (s *execution) validateCall(original toolapi.Call) (validatedCall, error) {
	call := original
	if err := call.CheckIdentity(); err != nil {
		return validatedCall{}, err
	}
	definition := toolDefinition(s.context.definitions, call.Name)
	if definition == nil {
		return validatedCall{}, faults.Errorf(diagcatalog.RunUnknownToolSelectADeclaredNativeFunction)
	}
	if len(call.Arguments) > s.limits.MaxArgumentBytes {
		return validatedCall{}, faults.Errorf(diagcatalog.RunArgumentsExceedTheConfiguredByteLimitNarrow, s.limits.MaxArgumentBytes)
	}
	var err error
	if validator, ok := s.runner.Tools.(toolapi.CallArgumentValidator); ok {
		err = validator.ValidateCallArguments(call, *definition)
	} else {
		_, err = toolapi.ValidateArguments(*definition, call.Arguments)
	}
	if err != nil {
		hint := "Not executed. Use catalog.describe for the declared arguments."
		var invalid *toolapi.ArgumentError
		if errors.As(err, &invalid) {
			hint = "Not executed. Expected " + invalid.Expected + ", received " + invalid.Actual + "."
		}
		if call.Name == "edit_file" {
			hint = "Not executed. Use tools.edit(path, oldText, newText) with one unique match from the current file."
		}
		return validatedCall{}, faults.Errorf(diagcatalog.RunArgumentValidationFailed, err, hint)
	}

	return validatedCall{call, *definition}, nil
}
