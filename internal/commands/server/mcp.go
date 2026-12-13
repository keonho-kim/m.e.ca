// Purpose: Bind MCP work to the selected workspace and its shutdown context.
// Pattern: Application use case.
// Usage: API.Call dispatches authenticated MCP requests here.
// Related: internal/mcp/runtime.go, internal/commands/server/operations.go.
package server

import (
	"context"

	"github.com/keonho-kim/meca/internal/mcp"
)

func (s *Service) MCP(ctx context.Context, q mcp.Request) ([]byte, error) {
	ctx, done, err := s.beginOperation(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	return s.options.MCP.Run(ctx, q)
}
