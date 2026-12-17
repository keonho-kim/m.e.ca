// Purpose: Describe redacted Swarm dashboard rows shared by the scheduler and observers.
// Pattern: Immutable event payload with stable identities within a request.
// Usage: Swarm publishes the initial rows once and sends individual revisions until completion.
// Related: internal/commands/teamrequest/dashboard.go, internal/serverapi/projection.go.
package work

type Assignment struct {
	ID                 string
	SourceTask         uint32
	Revision, Attempt  uint32
	Updated            string
	Status, Time, Mode string
	// Title is the redacted parent objective. Incremental notices omit it.
	Title                 string
	Phase, Tool, Progress string
}

type AssignmentUpdate struct {
	Replace bool
	Rows    []Assignment
}
