// Purpose: Own code execution, its native dialogue pair and final model-facing result.
// Pattern: Request-owned orchestration with nested durable effects.
// Usage: The decision loop dispatches validated model calls here.
// Related: internal/agent/run/code_dispatch.go, internal/agent/run/code_result.go.
package run

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/keonho-kim/meca/internal/agent/media"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/team/source"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/redaction"
	"github.com/keonho-kim/meca/internal/tools/codemode"
)

var errCodeBoundary = faults.New(diag.FailedPrecondition, diag.CodeModelBoundary)

type codeObservation struct {
	Tool   string          `json:"tool"`
	Value  json.RawMessage `json:"value"`
	Source *source.Public  `json:"source,omitempty"`
}

type codeExecution struct {
	written             []string
	completed           int
	problem             *codemode.Problem
	awaitIndex          int
	notExecuted         []string
	await               func(context.Context) (json.RawMessage, error)
	toolRejected        bool
	observed            int
	signature           [32]byte
	repeated            int
	call                toolapi.Call
	messageID           string
	replies             map[string]codemode.Reply
	observations        []codeObservation
	skillBytes          int
	images              []media.Image
	steered             bool
	terminal            error
	calls               int
	instructionRevision uint64
	transient           bool
	stable              bool
	observedThrough     int
	lastFailure         *codeObservation
	returnStatus        string
	fallback            codeFallback
}

func (s *execution) executeModelCall(ctx context.Context, reply modelapi.Response, call validatedCall, observedThrough int) error {
	reply.Calls = []toolapi.Call{call.call}
	if err := s.save(ctx, modelapi.Message{Role: "assistant", Content: reply.Text, Reasoning: reply.Reasoning, ReasoningState: reply.ReasoningState, Calls: reply.Calls, PreserveObservations: true}); err != nil {
		return err
	}
	if reply.Text != "" {
		if err := s.emit(runrecord.Event{Kind: "progress", Text: reply.Text}); err != nil {
			return err
		}
	}
	if s.runner.Delegation != nil && call.definition.Native {
		s.acknowledgeObservations(observedThrough)
		s.repetition = repetition{}
		return s.delegate(ctx, []validatedCall{call})
	}
	return s.executeCode(ctx, call.call, observedThrough)
}

func (s *execution) executeCode(ctx context.Context, call toolapi.Call, observedThrough int) error {
	state := &codeExecution{call: call, messageID: "code_" + rand.Text(), replies: make(map[string]codemode.Reply), instructionRevision: s.instructionRevision, observedThrough: observedThrough}
	s.code = state
	defer func() { s.code = nil }()
	s.checkpoint.Tool, s.checkpoint.Phase = codemode.Name, "execution"
	started := runrecord.Event{Kind: "tool_started", CallID: call.ID, Call: &call, Text: "Running code"}
	if err := s.persist(ctx, started); err != nil {
		return errors.Join(err, s.finishCode(ctx, state, nil, "not_executed", err))
	}
	if err := s.emit(started); err != nil {
		return errors.Join(err, s.finishCode(ctx, state, nil, "not_executed", err))
	}
	s.statistics.CountTools(1, 0)
	var input codemode.Program
	if err := json.Unmarshal(call.Arguments, &input); err != nil {
		return errors.Join(err, s.finishCode(ctx, state, nil, "not_executed", err))
	}
	codeCtx, cancel := context.WithDeadline(ctx, s.usage.deadline)
	defer cancel()
	result, err := input.Run(codeCtx, s.context.definitions, func(ctx context.Context, calls []codemode.Call, deliver codemode.Deliver) error {
		return s.dispatchCode(ctx, calls, deliver)
	})
	if state.await != nil && errors.Is(err, errCodeBoundary) && state.terminal == nil {
		resumed, waitErr := state.await(codeCtx)
		if waitErr != nil {
			err = waitErr
		} else {
			state.observations[state.awaitIndex].Value = resumed
		}
	}
	state.calls = result.Calls
	state.problem = result.Problem
	state.toolRejected = result.ToolRejected
	if state.observed == 0 && err != nil && !errors.Is(err, errCodeBoundary) && state.terminal == nil {
		if state.problem != nil && state.problem.Correction != "" {
			state.signature = callSignature(call.Name, nil, []byte(state.problem.Correction))
		} else {
			state.signature = callSignature(call.Name, call.Arguments, []byte(err.Error()))
		}
	} else if state.observed != 1 {
		state.signature = [32]byte{}
	}
	state.repeated = s.repeated(state.signature)
	status := "completed"
	if err != nil {
		status = "error"
	}
	if errors.Is(err, errCodeBoundary) {
		status, err = "needs_model", nil
	}
	if s.result.Departed && err == nil {
		status = "completed"
	}
	if status == "completed" && !s.result.Departed {
		state.returnStatus = "undefined"
		if result.Defined {
			state.returnStatus = "value"
		}
	}
	if saveErr := s.finishCode(ctx, state, result.Value, status, err); saveErr != nil {
		return errors.Join(err, saveErr, state.terminal)
	}
	if state.terminal != nil {
		return errors.Join(state.terminal, fatalBatchError(ctx, err), ctx.Err())
	}
	if state.repeated >= repeatLimit {
		if err != nil {
			return faults.New(diag.FailedPrecondition, diag.RunRepeatedInvalidCall, s.runner.Redact(err.Error()))
		}
		return faults.Errorf(diag.RunRepeatedTool)
	}
	if state.steered || state.await != nil {
		return err
	}
	return errors.Join(fatalBatchError(ctx, err), state.terminal, ctx.Err())
}

func (s *execution) finishCode(ctx context.Context, state *codeExecution, value json.RawMessage, status string, cause error) error {
	if len(value) == 0 {
		value = json.RawMessage(`null`)
	}
	value, err := redaction.RedactJSON(value, s.runner.Redact)
	if err != nil {
		return errors.Join(errRuntimeRecord, err)
	}
	// A returned skill document already reaches the model, including inside Promise.all.
	if state.skillBytes > 0 && state.returnStatus == "value" {
		// Compare objects using the same escaping as the JSON tool envelopes.
		var encoded bytes.Buffer
		json.HTMLEscape(&encoded, value)
		state.observations = slices.DeleteFunc(state.observations, func(o codeObservation) bool {
			return bytes.Contains(encoded.Bytes(), o.Value)
		})
	}
	var failure string
	if cause != nil {
		failure = excerpt(s.runner.Redact(cause.Error()), codemode.MaxErrorBytes)
		s.result.HadToolFailure = true
	}
	var fallback *codeFallback
	if (state.returnStatus == "undefined" || status == "needs_model") && (len(state.fallback.Outputs) != 0 || state.fallback.Truncated) {
		fallback = &state.fallback
	}
	advice := ""
	if state.repeated >= 2 && state.problem != nil && state.problem.Correction != "" {
		advice = "Repeated compiler error. " + state.problem.Correction
	} else if state.repeated >= 3 {
		advice = "The same operation returned the same result. Use the available result or change strategy."
	}
	body, err := json.Marshal(struct {
		Written         []string          `json:"written_files,omitempty"`
		Completed       int               `json:"completed_calls,omitempty"`
		Problem         *codemode.Problem `json:"problem,omitempty"`
		Advice          string            `json:"advice,omitempty"`
		Status          string            `json:"status"`
		ReturnStatus    string            `json:"return_status,omitempty"`
		Result          json.RawMessage   `json:"result"`
		Error           string            `json:"error,omitempty"`
		Calls           int               `json:"tool_calls"`
		NotExecuted     []string          `json:"not_executed,omitempty"`
		Observations    []codeObservation `json:"observations,omitempty"`
		LastToolFailure *codeObservation  `json:"last_tool_failure,omitempty"`
		Fallback        *codeFallback     `json:"fallback,omitempty"`
	}{state.written, state.completed, state.problem, advice, status, state.returnStatus, value, failure, state.calls, state.notExecuted, state.observations, state.lastFailure, fallback})
	if err != nil {
		return errors.Join(errRuntimeRecord, err)
	}
	event := runrecord.Event{Kind: "tool_succeeded", Call: &state.call, CallID: state.call.ID, Output: body, Text: "Code " + status}
	if state.toolRejected {
		// The inner call owns the failure. Its rejection stopped this script.
		event.Kind, event.Text = "tool_interrupted", "Code stopped by a failed tool call"
	} else if cause != nil {
		event.Kind, event.Text = "tool_failed", failure
		event.ErrorCode = faults.Code(cause)
	}
	checkpoint, err := s.checkpointEvent()
	if err != nil {
		return err
	}
	message := modelapi.Message{ID: state.messageID, Role: "tool", ToolCallID: state.call.ID, ToolName: codemode.Name, Content: string(body), Images: state.images}
	message.TransientObservation = state.transient && !state.stable && cause == nil
	message.AcknowledgesInput = cause == nil
	message.CompactScript = status == "completed" && cause == nil && len(state.written) > 0 && state.lastFailure == nil
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.save(recordCtx, message, event, checkpoint); err != nil {
		return err
	}
	if message.AcknowledgesInput {
		s.acknowledgeObservations(state.observedThrough)
	}
	if err := s.emit(event); err != nil && !(ctx.Err() != nil && errors.Is(err, ctx.Err())) {
		return errors.Join(errRuntimeRecord, err)
	}
	return nil
}
