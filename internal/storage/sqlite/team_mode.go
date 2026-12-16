// Purpose: Persist conversation mode preferences together or independently.
// Pattern: SQLite repository adapter.
// Usage: The TUI and headless composition read the mode independently of active participants.
// Related: internal/tui/session/team_state.go, internal/storage/sqlite/schema.go.
package sqlite

import (
	"context"
)

func (s *Store) TeamMode(ctx context.Context) (bool, error) {
	var enabled bool
	err := s.db.QueryRowContext(ctx, "SELECT team_enabled FROM sessions WHERE singleton=1").Scan(&enabled)
	return enabled, err
}
func (s *Store) SetTeamMode(ctx context.Context, enabled bool) error {
	_, err := s.execWrite(ctx, "UPDATE sessions SET team_enabled=? WHERE singleton=1", enabled)
	return err
}

// SetExecutionModes commits a Team preference and a Swarm transition together.
func (s *Store) SetExecutionModes(ctx context.Context, team, swarm *bool) error {
	if team == nil {
		if swarm == nil {
			return nil
		}
		return s.SetSwarmMode(ctx, *swarm)
	}
	if swarm == nil {
		return s.SetTeamMode(ctx, *team)
	}
	tx, closeTx, err := s.beginWrite(ctx)
	if err != nil {
		return err
	}
	defer closeTx()
	if _, err = tx.ExecContext(ctx, "UPDATE sessions SET team_enabled=? WHERE singleton=1", *team); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE session_options SET swarm=? WHERE singleton=1", *swarm); err != nil {
		return err
	}
	return tx.Commit()
}
