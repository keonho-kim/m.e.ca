// Purpose: Apply validated execution changes to one conversation and its global Swarm limit.
// Pattern: One session reservation across independent SQLite and config commits.
// Usage: The settings command supplies only changed fields and receives the committed snapshot.
// Related: internal/storage/sqlite/team_mode.go, internal/config/update.go, internal/serverapi/commands.go.
package server

import (
	"context"

	"github.com/keonho-kim/meca/internal/config"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type ExecutionSettings struct {
	Team, Swarm      *bool
	SwarmConcurrency *int32
}

func (s *Service) Configure(ctx context.Context, id string, patch ExecutionSettings) (Snapshot, error) {
	if patch.Team == nil && patch.Swarm == nil && patch.SwarmConcurrency == nil {
		return Snapshot{}, fault.New(diag.InvalidArgument, diag.ServerChangeExactlyOneSettingPerCommand)
	}
	if n := patch.SwarmConcurrency; n != nil {
		if err := config.CheckSwarmConcurrency(int(*n)); err != nil {
			return Snapshot{}, err
		}
	}
	change, err := s.beginTargetChange(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	defer change.finish()
	c := change.conversation
	if c == nil {
		return Snapshot{}, fault.New(diag.FailedPrecondition, diag.ServerOpenASessionFirst)
	}
	swarm, team := c.SwarmEnabled, c.TeamEnabled
	if patch.Swarm != nil {
		swarm = *patch.Swarm
	}
	if patch.Team != nil {
		team = *patch.Team
	}
	if swarm && patch.Team != nil {
		return Snapshot{}, fault.New(diag.InvalidArgument, diag.ExecutionSettingsConflict)
	}
	if !swarm && patch.SwarmConcurrency != nil {
		return Snapshot{}, fault.New(diag.FailedPrecondition, diag.SwarmDisabled)
	}
	if swarm != c.SwarmEnabled {
		if err := s.sessionIdle(c); err != nil {
			return Snapshot{}, err
		}
		if c.Team == nil || c.Team.Spawn == nil {
			return Snapshot{}, fault.New(diag.FailedPrecondition, diag.ServerTeamServiceIsUnavailable)
		}
	} else {
		patch.Swarm = nil
	}
	if team == c.TeamEnabled {
		patch.Team = nil
	} else if team && c.Team == nil {
		return Snapshot{}, fault.New(diag.FailedPrecondition, diag.ServerTeamServiceIsUnavailable)
	}
	if patch.SwarmConcurrency != nil && int(*patch.SwarmConcurrency) == change.config.SwarmConcurrency {
		patch.SwarmConcurrency = nil
	}
	modes := patch.Swarm != nil || patch.Team != nil
	if !modes && patch.SwarmConcurrency == nil {
		return s.targetState(c), nil
	}
	if modes {
		if err := c.History.SetExecutionModes(change.ctx, patch.Team, patch.Swarm); err != nil {
			return Snapshot{}, err
		}
	}
	// Publish the committed mode even if the separate global write fails.
	var next config.Config
	if n := patch.SwarmConcurrency; n != nil {
		next, err = s.options.UpdateConfig(change.ctx, func(cfg *config.Config) { cfg.SwarmConcurrency = int(*n) })
		if err != nil {
			if !modes {
				return Snapshot{}, err
			}
			patch.SwarmConcurrency = nil
			err = fault.New(diag.Internal, diag.ExecutionSettingsPartial, err)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if patch.Swarm != nil {
		c.Team.ClearAssignments()
	}
	c.SwarmEnabled, c.TeamEnabled = swarm, team
	if patch.SwarmConcurrency != nil {
		s.options.Config = next
	}
	s.publish(Event{Session: id, Record: eventKind("settings_changed"), Preferences: &ExecutionSettings{Team: &team, Swarm: &swarm, SwarmConcurrency: patch.SwarmConcurrency}})
	return s.sessionSnapshot(c), err
}

func (value *Snapshot) setSwarm(c *Conversation) {
	value.Swarm = c.SwarmEnabled
	value.Assignments = nil
	if value.Swarm {
		value.Assignments = c.Team.Assignments()
	}
}
