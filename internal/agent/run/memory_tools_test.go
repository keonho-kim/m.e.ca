// Purpose: Verify model-selected context release and saved-memory reads through Code Mode.
// Pattern: Scripted behavioral tests.
// Usage: go test ./internal/agent/run -run TestAgentMemory.
// Related: internal/agent/run/context_tools.go, internal/agent/memory/tools.go.
package run

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/compact"
	"github.com/keonho-kim/meca/internal/agent/memory"
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

type memoryReaderFixture struct{}

func (memoryReaderFixture) SearchMemory(context.Context, string, string, int64, int, func(string, int, int) (string, error)) (memory.Page, error) {
	return memory.Page{Matches: []memory.Match{{Sequence: 12, Role: "user", Excerpt: "prior decision: snapshots"}}, Complete: true}, nil
}
func (memoryReaderFixture) ReadMemory(context.Context, string, int64, int, int, func(string, int, int) (string, error)) (memory.Passage, error) {
	return memory.Passage{Sequence: 12, Role: "user", Text: "prior decision: snapshots"}, nil
}

func TestAgentMemorySearchCanReadItsSource(t *testing.T) {
	g := &generator{replies: []string{codeCall(`const found=await tools.search_memory({query:"prior decision"}); return await tools.read_memory({sequence:found.matches[0].sequence});`), "The prior decision was snapshots."}}
	e, j := &executor{}, &journal{}
	r := fixture(g, e, j)
	r.MemoryReader = memoryReaderFixture{}
	r.RedactRange = func(text string, start, end int) (string, error) { return text[start:end], nil }
	result, err := r.Run(t.Context(), "What was decided?", approve, emit)
	if err != nil || result.Status != record.Answered || e.executed != 0 {
		t.Fatalf("result=%+v local effects=%d err=%v", result, e.executed, err)
	}
	if len(g.requests) != 2 {
		t.Fatal("unexpected number of model decisions", len(g.requests))
	}
	foundSource := false
	for _, message := range g.requests[1].Messages {
		foundSource = foundSource || strings.Contains(message.Content, "prior decision")
	}
	if !foundSource {
		t.Fatal("memory source did not reach the model")
	}
}

func TestAgentMemoryReleasePreservesOriginalAndNextPair(t *testing.T) {
	large := strings.Repeat("historical command output ", 300)
	outcome, _ := json.Marshal(map[string]string{"body": large})
	g := &generator{replies: []string{
		codeCall(`return await tools.inspect_fixture({path:"large"});`),
		codeCall(`const status=await tools.context_status({}); return await tools.release_context({message_ids:[status.releasable[0].id]});`),
		"Done",
	}}
	e := &executor{outcomes: []toolapi.Result{{Content: outcome}}}
	j := &journal{}
	r := fixture(g, e, j)
	r.MemoryReader = memoryReaderFixture{}
	r.RedactRange = func(text string, start, end int) (string, error) { return text[start:end], nil }
	result, err := r.Run(t.Context(), "Inspect and release the old output", approve, emit)
	if err != nil || result.Status != record.Answered {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if len(g.requests) != 3 {
		t.Fatalf("requests=%d", len(g.requests))
	}
	last := g.requests[2]
	foundMarker, foundOriginal := false, false
	for _, message := range last.Messages {
		foundMarker = foundMarker || strings.Contains(message.Content, memory.ReleasedResult)
		foundOriginal = foundOriginal || strings.Contains(message.Content, large)
	}
	if !foundMarker || foundOriginal {
		t.Fatalf("released context marker=%t original=%t", foundMarker, foundOriginal)
	}
	foundOriginal = false
	for _, message := range j.messages {
		foundOriginal = foundOriginal || strings.Contains(message.Content, large)
	}
	if !foundOriginal {
		t.Fatal("release altered the saved original")
	}
}

func TestAgentMemoryStatusReportsDistinctResourceBudgets(t *testing.T) {
	now := time.Now()
	s := &execution{
		runner:     Runner{Session: "saved-session", Memory: &compact.Controller{ContextWindow: 16384}},
		limits:     Limits{MaxContextBytes: 1 << 20, MaxModelCalls: 12},
		usage:      requestBudget{ModelCalls: 3, deadline: now.Add(time.Minute)},
		statistics: runStatistics{started: now.Add(-time.Second)},
		messages:   []model.Message{{Role: "user", Content: "saved context"}},
	}
	op, err := s.prepareContextTool(toolapi.Call{Name: memory.StatusTool, Arguments: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := op.Execute(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		ContextBytes        int64 `json:"context_bytes"`
		ContextLimitBytes   int   `json:"context_limit_bytes"`
		ContextWindow       int   `json:"context_window_tokens"`
		TimeRemainingMillis int64 `json:"time_remaining_millis"`
		ModelCallsRemaining int   `json:"model_calls_remaining"`
		TeamCallsAvailable  *int  `json:"team_model_calls_available_now"`
	}
	if err := json.Unmarshal(result.Content, &status); err != nil {
		t.Fatal(err)
	}
	if status.ContextBytes != int64(len("saved context")) || status.ContextLimitBytes != 1<<20 || status.ContextWindow != 16384 || status.ModelCallsRemaining != 9 || status.TimeRemainingMillis <= 0 || status.TimeRemainingMillis > 60000 {
		t.Fatalf("resource status = %+v", status)
	}
	if status.TeamCallsAvailable != nil {
		t.Fatal("single-agent status reported a team reservation")
	}
	teamRemaining, teamAvailable := 4, 2
	s.runner.TeamModelCalls = func() (int, int) { return teamRemaining, teamAvailable }
	op, err = s.prepareContextTool(toolapi.Call{Name: memory.StatusTool, Arguments: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	teamRemaining, teamAvailable = 2, 0 // Another peer used calls after preparation.
	result, err = op.Execute(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(result.Content, &status); err != nil || status.ModelCallsRemaining != 2 || status.TeamCallsAvailable == nil || *status.TeamCallsAvailable != 0 {
		t.Fatalf("team resource status = %+v: %v", status, err)
	}
}

func TestAgentMemoryStatusKeepsOnlyLargestReleasableResults(t *testing.T) {
	s := &execution{runner: Runner{Session: "saved-session"}, limits: DefaultLimits(), statistics: runStatistics{started: time.Now()}}
	for i := 0; i < 32; i++ {
		s.messages = append(s.messages, model.Message{ID: "result-" + strconv.Itoa(i), Role: "tool", ToolName: "codemode", Content: strings.Repeat("x", 4097+i)})
	}
	op, err := s.prepareContextTool(toolapi.Call{Name: memory.StatusTool, Arguments: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := op.Execute(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Releasable []contextCandidate `json:"releasable"`
	}
	if err := json.Unmarshal(result.Content, &status); err != nil {
		t.Fatal(err)
	}
	if len(status.Releasable) != 16 || status.Releasable[0].ID != "result-31" || status.Releasable[15].ID != "result-16" {
		t.Fatalf("largest results = %+v", status.Releasable)
	}
}

func TestAgentMemoryReleaseRejectsStaleAndDuplicateIDs(t *testing.T) {
	s := &execution{runner: Runner{Session: "saved-session"}, messages: []model.Message{{ID: "result-1", Role: "tool", ToolName: "codemode", Content: strings.Repeat("x", 5000)}}}
	for _, arguments := range []string{
		`{"message_ids":["missing"]}`,
		`{"message_ids":["result-1","result-1"]}`,
	} {
		if _, err := s.prepareContextTool(toolapi.Call{Name: memory.ReleaseTool, Arguments: json.RawMessage(arguments)}); err == nil {
			t.Fatalf("accepted stale or duplicate context release: %s", arguments)
		}
	}
}
