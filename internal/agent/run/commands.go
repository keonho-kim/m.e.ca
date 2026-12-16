// Purpose: Preserve asynchronous command completions and resolve outstanding commands before reporting.
// Pattern: Serial resource observation boundary.
// Usage: The decision loop collects results; request shutdown cancels and joins owned commands.
// Related: internal/agent/tool/commands.go, internal/agent/run/run.go.
package run

import (
	"context"
	"encoding/json"
	"errors"

	"time"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
)

func (s *execution) collectCommands(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	commands, ok := s.runner.Tools.(toolapi.CommandExecutor)
	if !ok {
		return false, nil
	}
	completed, err := commands.CollectCommands()
	if err != nil {
		return false, errors.Join(errRuntimeRecord, err)
	}
	var terminal error
	for _, finished := range completed {
		result := finished.Result
		if !commandOutputUnavailable(result) {
			result.Capture, err = commands.CommandCapture(ctx, finished.ID)
			if err != nil {
				result, err = s.failedCommandCapture(result, finished.ID, err)
				if err != nil {
					return false, errors.Join(errRuntimeRecord, err)
				}
			}
		}
		status := "tool_succeeded"
		if result.Failed {
			status = "tool_failed"
		}
		arguments, err := json.Marshal(struct {
			Reason  string `json:"reason,omitempty"`
			Command string `json:"command"`
		}{Reason: s.runner.Redact(finished.Reason), Command: finished.Command})
		if err != nil {
			return false, errors.Join(errRuntimeRecord, err)
		}
		call := toolapi.Call{ID: finished.CallID, ExecutionID: finished.ExecutionID, ParentExecutionID: finished.ParentExecutionID, BatchID: finished.BatchID, Name: "execute_command", Arguments: arguments}
		op := toolapi.Operation{RunID: s.checkpoint.ID, CallID: finished.CallID, Name: "execute_command", Command: finished.Command, Started: result.Started, Status: status, Process: result.Process, Failure: result.Failure, Result: result.Summary, Revision: s.checkpoint.ChangeRevision}
		s.checkpoint.Work.Observe(op)
		s.checkpoint.Observation = result.Summary
		s.result.HadToolFailure = s.result.HadToolFailure || result.Failed
		event := runrecord.Event{Kind: "command_finished", CallID: call.ID, Call: &call, Operation: &op, Output: result.Content, Capture: result.Capture, Text: result.Summary}
		checkpoint, err := s.checkpointEvent()
		if err != nil {
			return false, err
		}
		events := []runrecord.Event{event, checkpoint}
		// Keep the original JSON identical to the outcome payload. Context
		// projection supplies the observation label without duplicating storage.
		message := modelapi.Message{Role: "system", Content: string(result.Content), ToolCallID: call.ID, ToolName: call.Name}
		if err := s.save(ctx, message, events...); err != nil {
			if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
				return false, ctx.Err()
			}
			return false, err
		}
		if err := commands.AcknowledgeCommand(finished.ID); err != nil {
			return false, errors.Join(errRuntimeRecord, err)
		}
		s.commandRevision++
		event.Capture = nil
		if err := s.emit(event); err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
			return false, err
		}
		if commandOutputUnavailable(result) {
			terminal = errors.Join(terminal, errRuntimeRecord, result.Failure)
		}
	}
	return len(completed) > 0, terminal
}

func commandOutputUnavailable(result toolapi.Result) bool {
	return result.Failure != nil && diag.Semantic(result.Failure.Code) == diag.PersistenceFailed
}

func (s *execution) pendingCommands(ctx context.Context) (bool, error) {
	commands, ok := s.runner.Tools.(toolapi.CommandExecutor)
	if !ok || !commands.HasCommands() {
		return false, ctx.Err()
	}
	// Subscribe before collecting so completion cannot race the start of the wait.
	updates := commands.CommandUpdates()
	wait, cancel := context.WithDeadline(ctx, s.usage.deadline)
	defer cancel()
	steering := s.runner.SteeringReady
	for {
		if changed, err := s.collectCommands(ctx); err != nil || changed {
			return changed, err
		}
		if !commands.HasCommands() {
			return false, nil
		}
		select {
		case <-wait.Done():
			return false, s.checkTimeBudget(ctx)
		case <-updates:
		case _, open := <-steering:
			if !open {
				steering = nil
			}
			if changed, err := s.admitInstructions(ctx); changed || err != nil {
				return changed, err
			}
		}
	}
}

func (s *execution) stopCommands(ctx context.Context) error {
	commands, ok := s.runner.Tools.(toolapi.CommandExecutor)
	if !ok {
		return nil
	}
	commands.StopCommands()
	flush, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	_, err := s.collectCommands(flush)
	return err
}
