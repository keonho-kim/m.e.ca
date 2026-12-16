// Purpose: Own code execution, bridge and resource failure messages.
// Pattern: Central diagnostic catalog.
// Usage: The code runtime and agent execution owner report these failures.
// Related: internal/tools/codemode/engine.go, internal/agent/run/codemode.go.
package catalog

const (
	CodeInvalidInput     Message = "code must be nonempty UTF-8 and no larger than %d bytes"
	CodeTransform        Message = "TypeScript conversion failed: %s"
	CodeToolReference    Message = "code execution failed: %s. Use return await %s(args) with an argument object inside codemode. Do not repeat completed calls."
	CodeLookupReference  Message = "code execution failed: %s. Use catalog.%s inside codemode."
	CodeRuntime          Message = "code execution failed: %s"
	CodeResourceLimit    Message = "code execution exceeded its %s limit"
	CodeInvalidBridge    Message = "invalid code tool bridge request"
	CodeUnknownTool      Message = "code requested unavailable tool %q. Use catalog.search with a keyword to find available tools."
	CodeUnawaited        Message = "code returned with unfinished tool calls; await every tool call before returning"
	CodeUnresolved       Message = "code is waiting on a Promise with no pending tool calls; timers and external I/O are unavailable"
	CodeInvalidResult    Message = "code must return a JSON-serializable value: %s"
	CodeDispatchMismatch Message = "code tool dispatcher returned an unknown or missing result"
	CodeModelBoundary    Message = "new model input is available; inspect it before generating the next code"
	CodeNestedTool       Message = "Call codemode with a code string containing return await %s(args). Replace args with the argument object."
	CodeOnlyTool         Message = "Call only codemode. Inside its code use return await tools.<name>({...})."
)
