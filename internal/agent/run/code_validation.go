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
	if len(calls) > 0 && s.runner.Delegation != nil {
		if len(calls) != 1 || (calls[0].Name != codemode.Name && calls[0].Name != "delegate") {
			problems := make([]error, len(calls))
			problems[0] = faults.New(diag.InvalidArgument, diag.SwarmSingleCall)
			return nil, problems
		}
		if calls[0].Name == "delegate" {
			call := calls[0]
			call.ParentExecutionID = ""
			v, err := s.validateCall(call)
			if err != nil {
				return nil, []error{err}
			}
			v.call = s.identifyCall(call)
			return []validatedCall{v}, nil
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
