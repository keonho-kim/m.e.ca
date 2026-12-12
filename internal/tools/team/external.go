// Purpose: Admit non-filesystem host operations without interpreting app resource IDs as paths.
// Pattern: Team instruction-boundary decorator over an explicitly routed external executor.
// Usage: Prepare delegates registered external names here; local file admission remains unchanged.
// Related: internal/tools/team/executor.go, internal/tools/external/executor.go.
package team

import (
	"context"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/policy"
)

type externalOperation struct {
	executor  *Executor
	operation tool.Execution
}

func (e *Executor) prepareExternal(ctx context.Context, scope policy.Scope, call tool.Call) (tool.Execution, error) {
	if !e.Peer.HasSpoken() {
		return nil, fault.New(diag.FailedPrecondition, diag.TeamNothingExecutedTellYourTeammatesYourContribution)
	}
	if err := e.Peer.CheckUserDecision(); err != nil {
		return nil, err
	}
	op, err := e.Local.Prepare(ctx, scope, call)
	if err != nil {
		return nil, err
	}
	return &externalOperation{executor: e, operation: op}, nil
}
func (o *externalOperation) Preparation() tool.Preparation { return o.operation.Preparation() }
func (o *externalOperation) Release()                      { tool.Release(o.operation) }
func (o *externalOperation) Execute(ctx context.Context) (tool.Result, error) {
	defer o.Release()
	if err := o.executor.Peer.CheckUserDecision(); err != nil {
		return tool.Result{}, err
	}
	return o.operation.Execute(ctx)
}
