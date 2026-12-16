// Purpose: Verify command completions during generation and preparation.
// Pattern: Model I/O integration tests.
// Usage: Runtime tests distinguish empty registries and pending completion ownership.
// Related: internal/agent/run/command_generation.go, internal/agent/run/commands.go.
package run

import (
	"context"
	"testing"

	model "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/tool"
)

type countedCommandQueries struct {
	*commandFixture
	collections int
}

func (e *countedCommandQueries) CollectCommands() ([]tool.CommandCompletion, error) {
	e.collections++
	return nil, nil
}

func TestGenerationCollectsPendingCompletions(t *testing.T) {
	for _, pending := range []bool{false, true} {
		e := &countedCommandQueries{commandFixture: &commandFixture{executor: &executor{}, completed: pending}}
		r := fixture(&generator{}, e.executor, &journal{})
		r.Tools = e
		s := execution{runner: r}
		send := func(_ context.Context, emit func(model.Event) error) error {
			return emit(model.Event{Done: true})
		}
		if err := s.observeModelIO(context.Background(), send, func(model.Event) error { return nil }); err != nil {
			t.Fatal(err)
		}
		if pending && e.collections != 1 || !pending && e.collections != 0 {
			t.Fatal("unexpected completion collection", pending, e.collections)
		}
	}
}

func TestPreparationObservesCommandsWithoutStreamEvents(t *testing.T) {
	e := &countedCommandQueries{commandFixture: &commandFixture{executor: &executor{}, completed: true}}
	s := execution{runner: Runner{Tools: e}}
	err := s.observeModelIO(t.Context(), func(_ context.Context, emit func(model.Event) error) error {
		if emit != nil {
			t.Error("preparation received a stream emitter")
		}
		return nil
	}, nil)
	if err != nil || e.collections != 1 {
		t.Fatalf("collections=%d error=%v", e.collections, err)
	}
}
