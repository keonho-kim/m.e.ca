// Purpose: Calculate output speed from an explicit measured count and interval.
// Pattern: Immutable measurement value.
// Usage: Attempt metrics and transcript summaries supply their observed measurement interval.
// Related: internal/agent/record/events.go, internal/agent/usage/snapshot.go, internal/agent/record/statistics.go.
package record

import "time"

type Throughput struct {
	Output   int64         `json:"output_tokens"`
	Duration time.Duration `json:"duration_ns"`
}

func (t Throughput) Rate() *float64 {
	if t.Output < 0 || t.Duration <= 0 {
		return nil
	}
	rate := float64(t.Output) / t.Duration.Seconds()
	return &rate
}
