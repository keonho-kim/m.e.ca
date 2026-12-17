// Purpose: Validate model calls against the tools exposed in this mode.
// Pattern: Input boundary for Code Mode and direct Swarm delegation.
// Usage: The decision loop validates the complete response before saving or running code.
// Related: internal/tools/codemode/catalog.go, internal/agent/run/codemode.go.
package run

import (
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/tools/codemode"
)

func (s *execution) validateModelCalls(calls []toolapi.Call) ([]validatedCall, []error) {
	if d := s.runner.Delegation; len(calls) > 0 && d != nil {
		var def toolapi.Definition
		for _, candidate := range d.Definitions() {
			if calls[0].Name == candidate.Name {
				def = candidate
				break
			}
		}
		native := def.Name != ""
		code := calls[0].Name == codemode.Name && d.Submitted() && !d.Pending()
		if len(calls) != 1 || (!native && !code) {
			problems := make([]error, len(calls))
			problems[0] = faults.New(diag.InvalidArgument, diag.SwarmSingleCall)
			return nil, problems
		}
		if native {
			call := calls[0]
			call.ParentExecutionID = ""
			if err := call.CheckIdentity(); err != nil {
				return nil, []error{err}
			}
			if len(call.Arguments) > s.limits.MaxArgumentBytes {
				return nil, []error{faults.Errorf(diag.RunArgumentsExceedTheConfiguredByteLimitNarrow)}
			}
			if _, err := toolapi.ValidateArguments(def, call.Arguments); err != nil {
				return nil, []error{err}
			}
			return []validatedCall{{s.identifyCall(call), def}}, nil
		}
	}
	definition := s.context.codeDefinition
	validated := make([]validatedCall, len(calls))
	var problems []error
	for i, call := range calls {
		call.ParentExecutionID = ""
		err := call.CheckIdentity()
		if err == nil && call.Name != codemode.Name {
			if s.toolDefinition(call.Name) != nil {
				err = faults.New(diag.InvalidArgument, diag.CodeNestedTool, codemode.Reference(call.Name))
			} else {
				err = faults.New(diag.InvalidArgument, diag.CodeOnlyTool)
			}
		}
		if err == nil && len(call.Arguments) > s.limits.MaxArgumentBytes {
			err = faults.Errorf(diag.RunArgumentsExceedTheConfiguredByteLimitNarrow, s.limits.MaxArgumentBytes)
		}
		if err == nil {
			_, err = toolapi.ValidateArguments(definition, call.Arguments)
		}
		if err != nil {
			if problems == nil {
				problems = make([]error, len(calls))
			}
			problems[i] = err
		} else {
			validated[i] = validatedCall{s.identifyCall(call), definition}
		}
	}
	return validated, problems
}
