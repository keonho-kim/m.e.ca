// Purpose: Bind steering to one live request without replaying effects.
// Pattern: Request-owned control boundary.
// Usage: Authenticated steering commands queue instructions for the running request.
// Related: internal/commands/server/tasks.go, internal/agent/run/prepare_execution.go.
package server

import (
	"strings"
	"unicode/utf8"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (s *Service) Steer(task, text string) error {
	if strings.TrimSpace(text) == "" || !utf8.ValidString(text) {
		return faults.New(diagcatalog.InvalidArgument, diagcatalog.ServerAUTFInstructionIsRequired)
	}
	if err := checkText(text, 1<<20); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.currentRequest(task)
	if err != nil {
		return err
	}
	if r.task.Status != "running" {
		return faults.New(diagcatalog.Conflict, diagcatalog.ServerRequestIsCanceling)
	}
	if r.compactOnly {
		return faults.New(diagcatalog.Conflict, diagcatalog.ManualCompactionSteering)
	}
	if len(r.steering) >= 16 || r.steeringBytes+len(text) > 1<<20 {
		return faults.New(diagcatalog.ResourceExhausted, diagcatalog.ServerSteeringQueueIsFull)
	}
	r.steering = append(r.steering, text)
	r.steeringBytes += len(text)
	select {
	case r.steeringReady <- struct{}{}:
	default:
	}
	return nil
}

func (s *Service) pollSteering(r *request) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := r.steering
	r.steering, r.steeringBytes = nil, 0
	return values
}
