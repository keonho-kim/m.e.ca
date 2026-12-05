// Purpose: Verify per-call usage, retry accounting and original-value computation in evaluation.
// Pattern: Deterministic model-event contract tests.
// Usage: go test ./scripts/contexteval.
// Related: scripts/contexteval/evaluate.go, scripts/contexteval/fixture.go.
package main

import (
	"context"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

type evaluationGenerator struct {
	replies [][]modelapi.Event
}

func (g *evaluationGenerator) Generate(_ context.Context, _ modelapi.Request, emit func(modelapi.Event) error) error {
	reply := g.replies[0]
	g.replies = g.replies[1:]
	for _, event := range reply {
		if err := emit(event); err != nil {
			return err
		}
	}
	return nil
}

func (*evaluationGenerator) CompareTextTokens(context.Context, string, string, string) (int, int, error) {
	return 1000, 500, nil
}

func TestEvaluationRequiresUsageForEveryCall(t *testing.T) {
	for _, mode := range []string{"complete", "missing_last", "retried"} {
		t.Run(mode, func(t *testing.T) {
			first := modelapi.Event{Done: true, Calls: []toolapi.Call{{ID: "calc", Name: "codemode", Arguments: []byte("{\"code\":\"return 1;\"}")}}, Usage: &modelapi.TokenUsage{Input: 10, Output: 3}}
			last := modelapi.Event{Done: true, Delta: "{\"ok\":true}", Usage: &modelapi.TokenUsage{Input: 11, Output: 4}}
			if mode == "missing_last" {
				last.Usage = nil
			}
			final := []modelapi.Event{last}
			if mode == "retried" {
				final = []modelapi.Event{{Delta: "partial", Usage: &modelapi.TokenUsage{Input: 12, Output: 2}}, {Retry: &modelapi.Retry{}}, last}
			}
			g := &evaluationGenerator{replies: [][]modelapi.Event{{first}, final}}
			c := evalCase{name: "fixture", body: envelope("1"), question: "Return {\"ok\":true}.", expected: "{\"ok\":true}"}
			s := evaluate(t.Context(), g, "fixture", c, false, "")
			wantCalls, wantInput := 2, int64(21)
			if mode == "retried" {
				wantCalls, wantInput = 3, 33
			}
			if !s.Correct || (s.Error != "") != (mode == "missing_last") || s.ModelCalls != wantCalls || len(s.Calls) != wantCalls {
				t.Fatalf("evaluation=%+v", s)
			}
			if mode != "missing_last" && s.InputTokens != wantInput {
				t.Fatal("evaluation lost measured usage", s.InputTokens)
			}
			if mode == "retried" && !s.Calls[1].Retried {
				t.Fatal("retried model work was hidden")
			}
		})
	}
}
