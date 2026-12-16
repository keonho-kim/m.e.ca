// Purpose: Apply validated execution changes to one conversation and its global Swarm limit.
// Pattern: One session reservation across independent SQLite and config commits.
// Usage: The settings command supplies only changed fields and receives the committed snapshot.
// Related: internal/storage/sqlite/team_mode.go, internal/config/update.go, internal/serverapi/commands.go.
package server

import (
	"context"

	"github.com/keonho-kim/meca/internal/agent/work"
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
	mode := c.Mode
	switch {
	case patch.Team != nil && *patch.Team && patch.Swarm != nil && *patch.Swarm:
		return Snapshot{}, fault.New(diag.InvalidArgument, diag.ExecutionSettingsConflict)
	case patch.Swarm != nil && *patch.Swarm:
		mode = work.Swarm
	case patch.Team != nil && *patch.Team:
		mode = work.Team
	case mode == work.Team && patch.Team != nil, mode == work.Swarm && patch.Swarm != nil:
		mode = work.Single
	}
	if mode != work.Swarm && patch.SwarmConcurrency != nil {
		return Snapshot{}, fault.New(diag.FailedPrecondition, diag.SwarmDisabled)
	}
	modeChanged := mode != c.Mode
	if modeChanged && (mode == work.Swarm || c.Mode == work.Swarm) {
		if err := s.sessionIdle(c); err != nil {
			return Snapshot{}, err
		}
	}
	if mode != work.Single && (c.Team == nil || mode == work.Swarm && c.Team.Spawn == nil) {
		return Snapshot{}, fault.New(diag.FailedPrecondition, diag.ServerTeamServiceIsUnavailable)
	}
	if patch.SwarmConcurrency != nil && int(*patch.SwarmConcurrency) == change.config.SwarmConcurrency {
		patch.SwarmConcurrency = nil
	}

	if !modeChanged && patch.SwarmConcurrency == nil {
		return s.targetState(c), nil
	}
	if modeChanged {
		if err := c.History.SetExecutionMode(change.ctx, mode); err != nil {
			return Snapshot{}, err
		}
	}
	// Publish the committed mode even if the separate global write fails.
	var next config.Config
	if n := patch.SwarmConcurrency; n != nil {
		next, err = s.options.UpdateConfig(change.ctx, func(cfg *config.Config) { cfg.SwarmConcurrency = int(*n) })
		if err != nil {
			if !modeChanged {
				return Snapshot{}, err
			}
			patch.SwarmConcurrency = nil
			err = fault.New(diag.Internal, diag.ExecutionSettingsPartial, err)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if modeChanged && c.Team != nil {
		c.Team.ClearAssignments()
	}
	c.Mode = mode
	team, swarm := mode == work.Team, mode == work.Swarm
	if patch.SwarmConcurrency != nil {
		s.options.Config = next
	}
	s.publish(Event{Session: id, Record: eventKind("settings_changed"), Preferences: &ExecutionSettings{Team: &team, Swarm: &swarm, SwarmConcurrency: patch.SwarmConcurrency}})
	return s.sessionSnapshot(c), err
}

func (value *Snapshot) setMode(c *Conversation) {
	value.Team = c.Mode == work.Team
	value.Swarm = c.Mode == work.Swarm
	value.Assignments = nil
	if value.Swarm {
		value.Assignments = c.Team.Assignments()
	}
}
