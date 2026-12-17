// Purpose: Own code execution, bridge and resource failure messages.
// Pattern: Central diagnostic catalog.
// Usage: The code runtime and agent execution owner report these failures.
// Related: internal/tools/codemode/engine.go, internal/agent/run/codemode.go.
package catalog

const (
	CompilerInstall      Message = "Cannot install the embedded TypeScript compiler: %w"
	CompilerExecution    Message = "TypeScript compiler failed: %w"
	CompilerIntegrity    Message = "The installed TypeScript compiler failed integrity checks."
	CodePreflight        Message = "No operations ran. %s"
	CodeNotCallable      Message = "code execution failed: %s. Check the receiver type and exact callable path with catalog.search or catalog.describe. Inspect completed calls before retrying."
	CodeInvalidInput     Message = "code must be nonempty UTF-8 and no larger than %d bytes"
	CodeToolReference    Message = "code execution failed: %s. Use return await %s inside codemode. Do not repeat completed calls."
	CodeLookupReference  Message = "code execution failed: %s. Use catalog.%s inside codemode."
	CodeTimerReference   Message = "code execution failed: %s. No timers or sleep. Use tools.wait_command for your own pending command. Peer updates arrive automatically. Continue independent work and preserve completed effects."
	CodeRuntime          Message = "code execution failed: %s"
	CodeResourceLimit    Message = "code execution exceeded its %s limit"
	CodeInvalidBridge    Message = "invalid code tool bridge request"
	CodeUnknownTool      Message = "code requested unavailable tool %q. Use catalog.search with a keyword to find available tools."
	CodeUnawaited        Message = "code returned with unfinished tool calls; await every tool call before returning"
	CodeUnresolved       Message = "code is waiting on a Promise with no pending tool calls; timers and external I/O are unavailable"
	CodeInvalidResult    Message = "code must return a JSON-serializable value: %s"
	CodeDispatchMismatch Message = "code tool dispatcher returned an unknown or missing result"
	CodeModelBoundary    Message = "new model input is available; inspect it before generating the next code"
	CodeNestedTool       Message = "Inside codemode use return await %s."
	CodeSingleCall       Message = "Nothing ran. Send one codemode call per response. Group independent operations with Promise.all inside it. Review new instructions before dependent work."
	CodeOnlyTool         Message = "Call only codemode. Use declared functions inside the script."
)
