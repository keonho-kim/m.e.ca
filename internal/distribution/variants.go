// Purpose: Identify adapters included in local builds.
// Pattern: Distribution value contract.
// Usage: Startup checks which entry points are compiled.
// Related: internal/distribution/full.go, internal/distribution/tui.go, internal/distribution/server.go.
package distribution

type Kind string

const (
	TUI    Kind = "tui"
	Server Kind = "server"
	Full   Kind = ""
)
