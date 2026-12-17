// Purpose: Verify provider usage requests and cumulative stream snapshots, including exact zero counts.
// Pattern: HTTP contract tests.
// Usage: go test ./internal/provider/protocol -run TestTokenUsage.
// Related: internal/provider/protocol/chunk.go, internal/provider/protocol/request.go.
package protocol

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/provider/connection"
	"github.com/keonho-kim/meca/internal/provider/protocol/native"
)

func TestTokenUsageAccompaniesTextAndDoesNotBecomeStale(t *testing.T) {
	state := streamState{provider: connection.VLLM, State: native.State{Streaming: true}}
	var events []modelapi.Event
	emit := func(e modelapi.Event) error { events = append(events, e); return nil }
	if err := state.consume([]byte(`{"choices":[{"delta":{"content":"hi"}}],"usage":{"prompt_tokens":12,"completion_tokens":1}}`), false, emit); err != nil {
		t.Fatal(err)
	}
	last := events[len(events)-1]
	if last.Delta != "hi" || last.Usage == nil {
		t.Fatal("text detached from matching usage")
	}
	if err := state.consume([]byte(`{"choices":[{"delta":{"content":" again"}}]}`), false, emit); err != nil {
		t.Fatal(err)
	}
	state.Finished = true
	if err := state.complete(emit); err != nil {
		t.Fatal(err)
	}
	if events[len(events)-1].Usage != nil {
		t.Fatal("incomplete snapshot presented as final usage")
	}
}

func TestTokenUsageZeroIsReported(t *testing.T) {
	state := streamState{provider: connection.VLLM, State: native.State{Streaming: true}}
	var usage *modelapi.TokenUsage
	err := state.consume([]byte(`{"choices":[],"usage":{"prompt_tokens":0,"completion_tokens":0}}`), false, func(e modelapi.Event) error { usage = e.Usage; return nil })
	if err != nil || usage == nil || usage.Input != 0 || usage.Output != 0 {
		t.Fatalf("usage=%+v err=%v", usage, err)
	}
}

func TestTokenUsageOnErrorIsDeliveredBeforeRetry(t *testing.T) {
	state := streamState{provider: connection.VLLM, State: native.State{Streaming: true}}
	var usage *modelapi.TokenUsage
	err := state.consume([]byte(`{"error":{"message":"engine failed"},"usage":{"prompt_tokens":12,"completion_tokens":3}}`), false, func(e modelapi.Event) error { usage = e.Usage; return nil })
	if err == nil || usage == nil || usage.Input != 12 || usage.Output != 3 {
		t.Fatalf("error usage=%+v err=%v", usage, err)
	}
}

func TestOpenRouterRejectsNegativeCost(t *testing.T) {
	state := streamState{provider: connection.OpenRouter, State: native.State{Streaming: true}}
	err := state.consume([]byte(`{"choices":[],"usage":{"prompt_tokens":12,"completion_tokens":3,"cost":-0.1}}`), false, func(modelapi.Event) error {
		t.Fatal("invalid charge was emitted")
		return nil
	})
	if err == nil {
		t.Fatal("negative charge was accepted")
	}
}

func TestLiteLLMReportsOneCharge(t *testing.T) {
	for _, sample := range []struct {
		header, extra string
		want          float64
	}{
		{"0.012", "", 0.012}, {"0.012", `,"cost":0`, 0},
	} {
		response := &http.Response{Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":2` + sample.extra + `}}`))}
		response.Header.Set("X-LiteLLM-Response-Cost", sample.header)
		var cost *float64
		err := ReadResponse(context.Background(), response, connection.LiteLLM, func(e modelapi.Event) error {
			if e.Usage != nil {
				cost = e.Usage.Cost
			}
			return nil
		})
		response.Body.Close()
		if err != nil || cost == nil || *cost != sample.want {
			t.Fatal(cost, err)
		}
	}
}
