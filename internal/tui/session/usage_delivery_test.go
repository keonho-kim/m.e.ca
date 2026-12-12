// Purpose: Verify generation telemetry, coalescing and completion boundaries.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tui/session.
// Related: internal/tui/session/delivery.go, internal/tui/session/request_delivery.go, internal/tui/session/tokens.go.
package session

import (
	"context"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/inference"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestUsageDeliveryCoalescesWithoutBreakingText(t *testing.T) {
	for _, team := range []bool{false, true} {
		d := requestDelivery{team: team}
		queue := make(chan notice, 64)
		ctx := context.Background()
		for i := range 20 {
			if err := d.stream(ctx, queue, runrecord.Event{Kind: "stream", Agent: "Hana", Text: string(rune('a' + i))}); err != nil {
				t.Fatal(err)
			}
			e := runrecord.Event{Kind: "usage_progress", Agent: "Hana", Usage: &modelapi.TokenUsage{Output: int64(i)}}
			if err := d.post(ctx, queue, notice{Event: &e}); err != nil {
				t.Fatal(err)
			}
		}
		if len(queue) != 2 {
			t.Fatalf("team=%v: retained %d notices instead of two latest snapshots", team, len(queue))
		}
		for range 2 {
			e := (<-queue).Stream.take()
			if e == nil || e.Kind == "stream" && e.Text != "t" || e.Kind == "usage_progress" && e.Usage.Output != 19 {
				t.Fatal("latest text or measurement lost", e)
			}
		}
		first := runrecord.Event{Kind: "usage_progress", Usage: &modelapi.TokenUsage{Output: 20}}
		final := runrecord.Event{Kind: "usage", Usage: &modelapi.TokenUsage{Output: 20}}
		d.post(ctx, queue, notice{Event: &first})
		d.post(ctx, queue, notice{Event: &final})
		first.Usage = &modelapi.TokenUsage{Output: 1}
		d.post(ctx, queue, notice{Event: &first})
		if (<-queue).Stream.take().Usage.Output != 20 || (<-queue).Event.Kind != "usage" || (<-queue).Stream.take().Usage.Output != 1 {
			t.Fatal("measurements crossed a final usage boundary")
		}
	}
}

func TestMeasurementDeliveryPreservesFirstOutput(t *testing.T) {
	for _, team := range []bool{false, true} {
		a := screenFixture(t)
		delivery := requestDelivery{team: team}
		agent := ""
		if team {
			agent = "Ren"
		}
		started := time.Now()
		waiting := runrecord.ModelActivity{Role: inference.Agent, Started: started}
		producing := waiting
		producing.FirstOutput = started.Add(time.Second)
		for _, event := range []runrecord.Event{
			{Kind: "model_activity", Agent: agent, Activity: &waiting},
			{Kind: "usage_progress", Agent: agent, Activity: &waiting, Usage: &modelapi.TokenUsage{Input: 100}},
			{Kind: "model_activity", Agent: agent, Activity: &producing},
		} {
			if err := delivery.emit(a.ctx, a.ctx, a.events, event); err != nil {
				t.Fatal(err)
			}
		}
		for len(a.events) > 0 {
			a.receive(<-a.events)
		}
		_, activity := a.chat.currentAttempt()
		if activity == nil || activity.FirstOutput != producing.FirstOutput || a.chat.displayTokens().Input != 100 {
			t.Fatalf("team=%t: timing regressed or usage lost: activity=%+v usage=%+v", team, activity, a.chat.displayTokens())
		}
	}
}

func TestGenerationTokenSnapshotsAndFinals(t *testing.T) {
	a := screenFixture(t)
	update := func(kind string, input, output int64) {
		a.receiveRuntime(&runrecord.Event{Kind: kind, Usage: &modelapi.TokenUsage{Input: input, Output: output}, MeasuredDuration: time.Duration(output) * time.Second / 5})
	}
	update("usage_progress", 100, 10)
	update("usage_progress", 100, 15)
	if got := a.chat.displayTokens(); got.Input != 100 || got.Output != 15 {
		t.Fatalf("snapshots duplicated: %+v", got)
	}
	update("usage", 100, 15)
	a.receiveRuntime(&runrecord.Event{Kind: "generation_started"})
	if a.activity().Timing != nil {
		t.Fatal("a new generation displayed an old attempt")
	}
	update("usage_progress", 200, 25)
	update("usage", 200, 25)
	update("usage", 50, 5)
	if got := a.chat.displayTokens(); got.Input != 350 || got.Output != 45 || a.chat.tokenCurrent != (modelapi.TokenUsage{}) {
		t.Fatalf("final usage duplicated or lost: %+v", got)
	}
}
func TestGenerationCompactionDisplayStops(t *testing.T) {
	a := screenFixture(t)
	defer a.stopCompression()
	a.receiveRuntime(&runrecord.Event{Kind: "compaction_started"})
	if !a.activity().Compressing {
		t.Fatal("compression did not start")
	}
	a.receiveRuntime(&runrecord.Event{Kind: "compaction_finished"})
	if a.activity().Compressing {
		t.Fatal("compression display retained after completion")
	}
}
