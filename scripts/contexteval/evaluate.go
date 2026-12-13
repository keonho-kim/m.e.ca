// Purpose: Measure the entire represented conversation and retain per-attempt model usage.
// Pattern: Serial evaluation runner.
// Usage: main compares original and represented variants with the production Selector.
// Related: scripts/contexteval/fixture.go, internal/agent/context/representation/selector.go.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/keonho-kim/meca/internal/agent/context/representation"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
)

type evaluationModel interface {
	modelapi.Generator
	representation.TokenComparer
}

type callMeasurement struct {
	InputTokens   int64 `json:"input_tokens"`
	OutputTokens  int64 `json:"output_tokens"`
	UsageReported bool  `json:"usage_reported"`
	Retried       bool  `json:"retried"`
}

type sample struct {
	Case               string            `json:"case"`
	Variant            string            `json:"variant"`
	Repeat             int               `json:"repeat"`
	Changed            bool              `json:"changed"`
	Correct            bool              `json:"correct"`
	InputTokens        int64             `json:"input_tokens"`
	OutputTokens       int64             `json:"output_tokens"`
	RequestBytes       int64             `json:"request_bytes"`
	ElapsedMS          int64             `json:"elapsed_ms"`
	PreparationMS      int64             `json:"preparation_ms"`
	TokenizerMS        int64             `json:"tokenizer_ms"`
	TokenComparisons   int               `json:"token_comparisons"`
	TokenizerTextBytes int64             `json:"tokenizer_text_bytes"`
	FirstOutputMS      int64             `json:"first_output_ms"`
	ModelCalls         int               `json:"model_calls"`
	ToolCalls          int               `json:"tool_calls"`
	ToolFailures       int               `json:"tool_failures"`
	Calls              []callMeasurement `json:"calls"`
	SourceSHA256       string            `json:"source_sha256"`
	Trace              []string          `json:"trace,omitempty"`
	Answer             string            `json:"answer"`
	Error              string            `json:"error,omitempty"`
	ContextTag         string            `json:"context_tag,omitempty"`
}

type measuredCounter struct {
	client representation.TokenComparer
	sample *sample
	time   time.Duration
}

func (m *measuredCounter) CompareTextTokens(ctx context.Context, model, before, after string) (int, int, error) {
	started := time.Now()
	m.sample.TokenComparisons++
	m.sample.TokenizerTextBytes += int64(len(before) + len(after))
	first, second, err := m.client.CompareTextTokens(ctx, model, before, after)
	m.time += time.Since(started)
	return first, second, err
}

func evaluate(ctx context.Context, client evaluationModel, model string, c evalCase, represented bool, prefix string) sample {
	started := time.Now() // Include request construction, every transformation and tokenizer RPC.
	s := sample{Case: c.name, Variant: "original", ContextTag: prefix, SourceSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(c.body)))}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Minute)
	defer cancel()
	request := evaluationRequest(model, c, c.body, prefix)
	meter := measuredCounter{client: client, sample: &s}
	var selector *representation.Selector
	if represented {
		s.Variant = "represented"
		selector = representation.NewSelector(model, &meter)
	}
	var preparation time.Duration
	project := func(message *modelapi.Message) {
		if selector == nil {
			return
		}
		before := time.Now()
		selected := selector.Select(ctx, message.Content)
		preparation += time.Since(before)
		if selected.Err != nil && s.Error == "" {
			s.Error = selected.Err.Error()
		}
		s.Changed = s.Changed || selected.Content != message.Content
		message.Content = selected.Content
	}
	project(&request.Messages[3])
	var answer strings.Builder
	var err error
	for range 8 {
		var calls []toolapi.Call
		var usage modelapi.TokenUsage
		var seen bool
		var wireBytes int64
		record := func(retried bool) {
			s.Calls = append(s.Calls, callMeasurement{InputTokens: usage.Input, OutputTokens: usage.Output, UsageReported: seen, Retried: retried})
			s.ModelCalls++
			s.InputTokens += usage.Input
			s.OutputTokens += usage.Output
			s.RequestBytes += wireBytes
			if !seen && s.Error == "" {
				s.Error = diag.Text(diag.ContextEvalMissingUsage, s.ModelCalls)
			}
		}
		err = client.Generate(ctx, request, func(e modelapi.Event) error {
			if e.InputBytes > 0 {
				wireBytes = e.InputBytes
			}
			if e.Usage != nil {
				usage, seen = *e.Usage, true
			}
			if e.Retry != nil {
				record(true)
				usage, seen, calls = modelapi.TokenUsage{}, false, nil
				answer.Reset()
			}
			if e.Delta != "" && s.FirstOutputMS == 0 {
				s.FirstOutputMS = time.Since(started).Milliseconds()
			}
			if e.ReplaceOutput {
				answer.Reset()
			}
			answer.WriteString(e.Delta)
			calls = append(calls, e.Calls...)
			return nil
		})
		record(false)
		if err != nil || len(calls) == 0 {
			break
		}
		request.Messages = append(request.Messages, modelapi.Message{Role: "assistant", Content: answer.String(), Calls: calls})
		answer.Reset()
		for _, call := range calls {
			body, cause := executeFixture(ctx, c, call, &s)
			if cause != nil {
				err = cause
				break
			}
			message := modelapi.Message{Role: "tool", ToolCallID: call.ID, ToolName: call.Name, Content: body}
			project(&message)
			request.Messages = append(request.Messages, message)
		}
		if err != nil {
			break
		}
	}
	s.ElapsedMS = time.Since(started).Milliseconds()
	s.PreparationMS, s.TokenizerMS = preparation.Milliseconds(), meter.time.Milliseconds()
	s.Answer = answer.String()
	if err != nil {
		s.Error = err.Error()
	}
	var actual, expected any
	decode := func(text string, target *any) error {
		d := json.NewDecoder(strings.NewReader(text))
		d.UseNumber()
		return d.Decode(target)
	}
	text := strings.TrimSpace(s.Answer)
	text = strings.TrimPrefix(strings.TrimSuffix(text, "```"), "```json")
	s.Correct = json.Valid([]byte(strings.TrimSpace(text))) && decode(text, &actual) == nil && decode(c.expected, &expected) == nil && reflect.DeepEqual(actual, expected)
	return s
}

// A completed sample can contain an incorrect answer. Missing usage or a
// failed operation invalidates the measurement independently of that answer.
func sampleOutcomes(samples []sample) (mismatches, failures int) {
	for _, s := range samples {
		if s.Error != "" {
			failures++
		} else if !s.Correct {
			mismatches++
		}
	}
	return mismatches, failures
}
