// Purpose: Expose bounded working-context status and durable release candidates.
// Pattern: Request-owned internal tool operations.
// Usage: Code Mode dispatch isolates these operations from external effect tools.
// Related: internal/agent/run/context_release.go, internal/agent/memory/tools.go.
package run

import (
	"context"
	"encoding/json"
	"time"

	"github.com/keonho-kim/meca/internal/agent/memory"
	"github.com/keonho-kim/meca/internal/agent/model"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/processmemory"
)

type contextCandidate struct {
	ID    string `json:"id"`
	Bytes int    `json:"bytes"`
}

type contextTool struct {
	name       string
	session    string
	candidates []contextCandidate
	selected   []string
	bytes      int64
	window     int
	limit      int
	modelCalls int
	teamCalls  func() (remaining, available int)
	elapsed    int64
	deadline   time.Time
	usage      *model.TokenUsage
}

func (s *execution) prepareContextTool(call tool.Call) (tool.Execution, error) {
	op := &contextTool{name: call.Name, session: s.runner.Session, limit: s.limits.MaxContextBytes,
		modelCalls: max(0, s.limits.MaxModelCalls-s.usage.ModelCalls), teamCalls: s.runner.TeamModelCalls,
		elapsed: time.Since(s.statistics.started).Milliseconds(), deadline: s.usage.deadline}
	if s.runner.Memory != nil {
		op.window = s.runner.Memory.ContextWindow
	}
	if s.statistics.usage != nil {
		copy := s.statistics.usage.Clone()
		op.usage = &copy
	}
	if call.Name == memory.StatusTool {
		op.bytes = s.contextBaseBytes()
		for _, message := range s.messages {
			op.bytes += int64(message.ContextBytes())
			if !releasableCodeResult(message) {
				continue
			}
			candidate := contextCandidate{ID: message.ID, Bytes: len(message.Content)}
			if len(op.candidates) < 16 {
				op.candidates = append(op.candidates, candidate)
			} else if candidate.Bytes > op.candidates[15].Bytes {
				op.candidates[15] = candidate
			} else {
				continue
			}
			for i := len(op.candidates) - 1; i > 0 && op.candidates[i].Bytes > op.candidates[i-1].Bytes; i-- {
				op.candidates[i], op.candidates[i-1] = op.candidates[i-1], op.candidates[i]
			}
		}
		return op, nil
	}
	var input struct {
		MessageIDs []string `json:"message_ids"`
	}
	if err := json.Unmarshal(call.Arguments, &input); err != nil {
		return nil, err
	}
	if len(input.MessageIDs) == 0 {
		return nil, fault.New(diag.InvalidArgument, diag.ContextReleaseInvalid)
	}
	known := make(map[string]bool, len(input.MessageIDs))
	for _, id := range input.MessageIDs {
		if _, exists := known[id]; exists {
			return nil, fault.New(diag.InvalidArgument, diag.ContextReleaseDuplicate, id)
		}
		known[id] = false
	}
	for _, message := range s.messages {
		if releasableCodeResult(message) {
			if _, requested := known[message.ID]; requested {
				known[message.ID] = true
			}
		}
	}
	for _, id := range input.MessageIDs {
		if !known[id] {
			return nil, fault.New(diag.Conflict, diag.ContextReleaseStale, id)
		}
	}
	op.selected = input.MessageIDs
	return op, nil
}

func releasableCodeResult(message model.Message) bool {
	return message.Role == "tool" && message.ToolName == "codemode" && len(message.Content) > 4096 &&
		message.ID != "" && len(message.ID) <= 128 && !message.TransientObservation && len(message.Images) == 0
}

func (op *contextTool) Approval() tool.Approval {
	return tool.Approval{Name: op.name, Target: op.session}
}

func (op *contextTool) Execute(ctx context.Context, _ bool) (tool.Result, error) {
	if err := ctx.Err(); err != nil {
		return tool.Result{StartedKnown: true}, err
	}
	var body any
	if op.name == memory.StatusTool {
		modelCalls := op.modelCalls
		var teamAvailable *int
		if op.teamCalls != nil {
			remaining, available := op.teamCalls()
			modelCalls = min(modelCalls, max(0, remaining))
			available = max(0, available)
			teamAvailable = &available
		}
		var resident *uint64
		if bytes, err := processmemory.ResidentBytes(); err == nil {
			resident = &bytes
		}
		remaining := int64(0)
		if !op.deadline.IsZero() {
			remaining = max(0, time.Until(op.deadline).Milliseconds())
		}
		body = struct {
			ContextBytes        int64              `json:"context_bytes"`
			ContextLimitBytes   int                `json:"context_limit_bytes"`
			ContextWindow       int                `json:"context_window_tokens,omitempty"`
			ProcessRSSBytes     *uint64            `json:"process_rss_bytes,omitempty"`
			ElapsedMillis       int64              `json:"elapsed_millis"`
			TimeRemainingMillis int64              `json:"time_remaining_millis"`
			ModelCallsRemaining int                `json:"model_calls_remaining"`
			TeamCallsAvailable  *int               `json:"team_model_calls_available_now,omitempty"`
			Cumulative          *model.TokenUsage  `json:"cumulative_usage,omitempty"`
			Releasable          []contextCandidate `json:"releasable"`
		}{op.bytes, op.limit, op.window, resident, op.elapsed, remaining, modelCalls, teamAvailable, op.usage, op.candidates}
	} else {
		body = struct {
			Released []string `json:"released"`
		}{op.selected}
	}
	value, err := json.Marshal(body)
	if err != nil {
		return tool.Result{StartedKnown: true}, err
	}
	return tool.Result{Content: value, Summary: op.name + " completed", StartedKnown: true}, nil
}
