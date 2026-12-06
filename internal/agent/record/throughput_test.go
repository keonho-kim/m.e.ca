// Purpose: Verify explicit output measurements preserve zero counts and transient timing stays out of storage.
// Pattern: Pure measurement contract tests.
// Usage: go test ./internal/agent/record -run TestThroughput.
// Related: internal/agent/record/throughput.go, internal/agent/record/event_validation.go.
package record

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
)

func TestThroughputRate(t *testing.T) {
	for _, sample := range []struct {
		name  string
		value Throughput
		want  *float64
	}{
		{"observed", Throughput{Output: 50, Duration: 3 * time.Second}, new(50.0 / 3)},
		{"zero output", Throughput{Duration: time.Second}, new(0.0)},
		{"live precision", Throughput{Output: 1, Duration: 500 * time.Microsecond}, new(2000.0)},
		{"missing interval", Throughput{Output: 20}, nil},
		{"negative interval", Throughput{Output: 20, Duration: -time.Second}, nil},
		{"negative output", Throughput{Output: -1, Duration: time.Second}, nil},
	} {
		t.Run(sample.name, func(t *testing.T) {
			rate := sample.value.Rate()
			if rate == nil && sample.want != nil || rate != nil && (sample.want == nil || *rate != *sample.want) {
				t.Fatalf("measurement=%+v rate=%v want=%v", sample.value, rate, sample.want)
			}
		})
	}
}

func TestThroughputLivePrecisionAndNoDuplicatePersistence(t *testing.T) {
	event := Event{Kind: "usage", Usage: &modelapi.TokenUsage{Output: 1}, MeasuredDuration: 500 * time.Microsecond}
	if err := event.Check(); err == nil {
		t.Fatal("transient clock was accepted by persistence")
	}
	body, err := json.Marshal(event)
	if err != nil || strings.Contains(string(body), "MeasuredDuration") || strings.Contains(string(body), "500000") {
		t.Fatalf("transient duration was duplicated in storage: %s %v", body, err)
	}
	event.MeasuredDuration = 0
	if err := event.Check(); err != nil {
		t.Fatal("removing the transient sample did not leave a valid usage record:", err)
	}
}
