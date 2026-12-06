// Purpose: Declare external-host protocol failures at the central diagnostic boundary.
// Pattern: Diagnostic vocabulary.
// Usage: Host transport and external adapters use these bounded public messages.
// Related: internal/host, internal/provider/external, internal/tools/external.
package catalog

const (
	HostInvalid     Message = "invalid external host contract: %s"
	HostUnavailable Message = "external host is unavailable"
	HostConflict    Message = "external host connection or call conflicts with current state"
	HostDenied      Message = "external app denied this operation"
	HostCapacity    Message = "external host capacity is exhausted"
)
