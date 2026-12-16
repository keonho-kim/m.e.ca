// Purpose: Read and atomically persist one conversation execution mode.
// Pattern: SQLite repository adapter.
// Usage: The TUI and headless composition read the mode independently of active participants.
// Related: internal/tui/session/team_state.go, internal/storage/sqlite/schema.go.
package sqlite

import (
	"context"

	"github.com/keonho-kim/meca/internal/agent/work"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const modeColumn = "execution_mode INTEGER NOT NULL DEFAULT 0 CHECK(execution_mode IN (0,1,2))"

// Migrate both flags together. Conflicting or corrupt flags fail the CHECK
// and roll back the revision rather than choosing a mode for the user.
const migrateExecutionMode = `
ALTER TABLE session_options ADD COLUMN ` + modeColumn + `;
UPDATE session_options SET execution_mode = CASE
 WHEN swarm=0 AND (SELECT team_enabled FROM sessions WHERE singleton=1) IN (0,1)
 THEN (SELECT team_enabled FROM sessions WHERE singleton=1)
 WHEN swarm=1 AND (SELECT team_enabled FROM sessions WHERE singleton=1)=0 THEN 2
 ELSE -1 END;
ALTER TABLE session_options DROP COLUMN swarm;
ALTER TABLE sessions DROP COLUMN team_enabled;`

func (s *Store) ExecutionMode(ctx context.Context) (work.Mode, error) {
	var mode work.Mode
	err := s.db.QueryRowContext(ctx, "SELECT execution_mode FROM session_options WHERE singleton=1").Scan(&mode)
	if err == nil && mode > work.Swarm {
		return work.Single, fault.New(diag.IntegrityFailed, diag.ExecutionSettingsConflict)
	}
	return mode, err
}

func (s *Store) SetExecutionMode(ctx context.Context, mode work.Mode) error {
	if mode > work.Swarm {
		return fault.New(diag.InvalidArgument, diag.ExecutionSettingsConflict)
	}
	_, err := s.execWrite(ctx, "UPDATE session_options SET execution_mode=? WHERE singleton=1", mode)
	return err
}
