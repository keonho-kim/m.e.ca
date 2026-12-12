// Purpose: Charge context hydration and model projection to one execution-owned memory reservation.
// Pattern: Runtime resource ownership boundary.
// Usage: Memory refresh and request assembly reserve before allocating model context representations.
// Related: internal/processmemory/context.go, internal/agent/run/memory.go, internal/agent/run/start.go.
package run

import (
	"context"
	"errors"

	contextbuild "github.com/keonho-kim/meca/internal/agent/context"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
)

func (s *execution) contextBaseBytes() int64 {
	bytes := int64(len(s.context.system) + len(s.context.memoryContext) + len(s.checkpoint.Objective))
	for _, read := range s.context.skillReads {
		bytes += int64(read.ContextBytes())
	}
	return bytes
}

func contextMessageBytes(messages []modelapi.Message) int64 {
	var total int64
	for _, message := range messages {
		total += int64(message.ContextBytes())
	}
	return total
}

func (s *execution) reserveContext(bytes int64) error {
	if s.context.contextMemory == nil {
		return nil
	}
	// Account source values, sanitized projections and request serialization.
	// This logical bound complements input/result budgets; it is not an OS quota.
	return s.context.contextMemory.Resize(3 * (bytes + s.contextBaseBytes() + s.context.catalogBytes))
}

func (s *execution) restoreHistory(ctx context.Context) error {
	if s.context.historyLoaded {
		return nil
	}
	var through int64
	if memory := s.runner.Memory; memory != nil {
		if err := memory.Load(ctx); err != nil {
			return err
		}
		s.context.memoryContext, through = memory.Context()
	}
	if err := s.loadContext(ctx, through); err != nil {
		return err
	}
	s.context.historyLoaded = true
	return nil
}

func (s *execution) loadContext(ctx context.Context, through int64) error {
	s.context.messages = nil
	s.context.projection = contextbuild.Projection{}
	if err := s.reserveContext(0); err != nil {
		return err
	}
	reserve := func(bytes int) error { return s.reserveContext(int64(bytes)) }
	messages, err := s.runner.Journal.ContextMessages(ctx, s.runner.Session, through, s.limits.MaxContextBytes, s.runner.ImageInput, reserve)
	if err != nil {
		return errors.Join(err, s.reserveContext(0))
	}
	s.context.messages = messages
	s.restoreObservationReads()
	return nil
}
