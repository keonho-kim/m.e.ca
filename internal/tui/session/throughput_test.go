// Purpose: Verify current call timing and token totals follow their independent lifetimes.
// Pattern: Terminal event projection tests.
// Usage: go test ./internal/tui/session -run TestThroughput.
// Related: internal/tui/session/runtime_events.go, internal/tui/view/tokens.go.
package session

import (
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/usage"
	"github.com/keonho-kim/meca/internal/agent/work"
)

func TestThroughputAcrossNestedAssignments(t *testing.T) {
	a := screenFixture(t)
	a.team.mode = work.Swarm
	a.work.state = workerAgent
	a.chat.tokenTotal = model.TokenUsage{Input: 123456, Output: 12345}
	a.chat.meter = usage.New(time.Now())
	team := a.chat.meter.Child()
	for _, n := range []int64{20, 40} {
		call := team.Child().Begin()
		call.Observe(&model.TokenUsage{Input: 100, Output: n, Cost: new(0.001)}, record.ModelActivity{Speed: record.OutputSpeed{Throughput: record.Throughput{Output: n, Duration: 2 * time.Second}}})
	}
	a.screen.SetSize(80, 24)
	a.render()
	if got := screenLine(a.screen, 0, 80); !strings.Contains(got, "TPS 30.0") || !strings.Contains(got, "$0.002") {
		t.Fatal(got)
	}
	a.showConfig()
	a.render()
	text := strings.Join(screenRows(a, 24), " ")
	for _, part := range []string{"123656 in", "12405 out", "30.0", "$0.002"} {
		if !strings.Contains(text, part) {
			t.Fatal(part, text)
		}
	}
}
