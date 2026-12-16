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

func (s *execution) toolDefinition(name string) *toolapi.Definition {
	for i := range s.context.definitions {
		if s.context.definitions[i].Name == name {
			return &s.context.definitions[i]
		}
	}
	return nil
}

func (s *execution) validateCall(original toolapi.Call) (validatedCall, error) {
	call := original
	if err := call.CheckIdentity(); err != nil {
		return validatedCall{}, err
	}
	definition := s.toolDefinition(call.Name)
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
		hint := "This operation did not execute. If it remains needed for the user's request, a subsequent call must satisfy the declared argument schema."
		var invalid *toolapi.ArgumentError
		if call.Name == "edit_file" && errors.As(err, &invalid) && invalid.Name == "edits" {
			hint = "This operation did not execute. A subsequent edit uses edits:[{old_text,new_text}] from completed reads of the unchanged original. old_text must match once; a read in this batch cannot supply source for its dependent edit."
		}
		return validatedCall{}, faults.Errorf(diagcatalog.RunArgumentValidationFailed, err, hint)
	}

	return validatedCall{call, *definition}, nil
}
