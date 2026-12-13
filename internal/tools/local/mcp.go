// Purpose: Expose only enabled MCP capabilities to model code.
// Pattern: Prepared tool operation.
// Usage: Executor.prepare dispatches a validated mcp call.
// Related: internal/mcp/runtime.go, internal/tools/local/catalog/catalog.go.
package local

import (
	"context"

	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/mcp"
	"github.com/keonho-kim/meca/internal/tools/mcptool"
)

type mcpOperation struct {
	operation
	server mcp.Server
}

func (op *mcpOperation) Execute(ctx context.Context) (tool.Result, error) {
	if err := op.claim(ctx); err != nil {
		return tool.Result{}, err
	}
	return mcptool.Execute(ctx, op.executor.mcp, op.input.Action, op.server, op.input.Params)
}

// A discovery wave can hold four bounded catalog results. Keep one request
// per connection so the scheduler never fills worker slots waiting on its gate.
func (e *Executor) planMCP(active, calls []tool.Call, maximum int) tool.BatchPlan {
	plan := tool.BatchPlan{PreparationConcurrency: 1}
	var used [4]string
	n := 0
	admit := func(call tool.Call) bool {
		if call.Name != "mcp" || n >= min(len(used), maximum) {
			return false
		}
		_, input, err := e.parsedCall(call)
		if err != nil {
			return false
		}
		server, metadata, err := mcptool.Bind(e.mcp, input.Action, input.Server)
		if err != nil || !metadata {
			return false
		}
		for _, id := range used[:n] {
			if id == server.Revision {
				return false
			}
		}
		used[n] = server.Revision
		n++
		return true
	}
	for _, call := range active {
		if !admit(call) {
			return plan
		}
	}
	for _, call := range calls {
		if !admit(call) {
			break
		}
		plan.Count++
	}
	if len(active) == 0 && plan.Count == 0 {
		plan.Count = 1
	}
	return plan
}
