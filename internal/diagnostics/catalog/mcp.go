// Purpose: Keep MCP failures free of external payloads and credentials.
// Pattern: Diagnostic catalog.
// Usage: Runtime operations report bounded errors.
// Related: internal/mcp/runtime.go.
package catalog

const (
	MCPInvalid Message = "invalid MCP request or configuration: %s"
	MCPError   Message = "MCP %s failed; check server availability, authentication and configuration"
	MCPStale   Message = "MCP server changed or unavailable; refresh the server list"
	MCPBudget  Message = "MCP capacity exceeded; narrow the request or close inactive connections"
)
