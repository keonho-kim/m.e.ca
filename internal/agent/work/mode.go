// Purpose: Represent the single execution mode of a conversation.
// Pattern: Domain value.
// Usage: Sessions persist one selection and snapshot it before a request starts.
// Related: internal/storage/sqlite/team_mode.go, internal/commands/server/execution_settings.go.
package work

type Mode uint8

const (
	Single Mode = iota
	Team
	Swarm
)

func (m Mode) String() string {
	switch m {
	case Team:
		return "Team"
	case Swarm:
		return "Swarm"
	default:
		return "Single"
	}
}
