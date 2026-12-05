// Purpose: Name the three supported executable distributions.
// Pattern: Distribution value contract.
// Usage: Startup selects upgrade targets; help and ordinary upgrades use the compiled Name.
// Related: internal/distribution/full.go, internal/distribution/tui.go, internal/distribution/server.go.
package distribution

type Kind string

const (
	TUI    Kind = "tui"
	Server Kind = "server"
	Full   Kind = "full"
)

func (kind Kind) Valid() bool {
	return kind == TUI || kind == Server || kind == Full
}
