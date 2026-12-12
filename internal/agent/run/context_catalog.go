// Purpose: Reserve generated catalog memory before initial construction or capability refresh.
// Pattern: Context-owned resource admission.
// Usage: Startup and confirmed image rejection rebuild the catalog through this one boundary.
// Related: internal/agent/run/context_memory.go, internal/tools/codemode/catalog_size.go.
package run

import "github.com/keonho-kim/meca/internal/tools/codemode"

func (s *execution) refreshCodeDefinition() error {
	previous := s.context.catalogBytes
	s.context.catalogBytes = codemode.DefinitionBytes(s.context.definitions)
	if err := s.reserveContext(contextMessageBytes(s.context.messages)); err != nil {
		s.context.catalogBytes = previous
		return err
	}
	s.context.codeDefinition = codemode.Definition(s.context.definitions)
	return nil
}
