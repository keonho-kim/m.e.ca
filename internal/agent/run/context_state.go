// Purpose: Own selected history, skill instructions, projections and reservations for one execution.
// Pattern: Plain request-owned state with explicit collaborators.
// Usage: The serial execution loop admits, releases and projects this working context.
// Related: internal/agent/run/context_memory.go, internal/agent/run/context.go, internal/agent/run/skill_retention.go.
package run

import (
	contextbuild "github.com/keonho-kim/meca/internal/agent/context"
	"github.com/keonho-kim/meca/internal/agent/context/representation"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/processmemory"
)

type contextState struct {
	catalogBytes           int64
	contextMemory          *processmemory.ContextLease
	projection             contextbuild.Projection
	toolRepresentation     *representation.Selector
	observationReadThrough int
	webFetchAllowance      int
	webFetchUserInput      string
	historyLoaded          bool
	system                 string
	definitions            []toolapi.Definition
	codeDefinition         toolapi.Definition
	messages               []modelapi.Message
	skillReads             []modelapi.Message
	skillReadIndex         map[string]int
	skillReadKeys          []string
	skillReadRevisions     map[string]string
	skillFileVersions      map[string]string
	skillReadBytes         int
	explicitSkills         []string
	memoryContext          string
	capacityRecovery       bool
}
