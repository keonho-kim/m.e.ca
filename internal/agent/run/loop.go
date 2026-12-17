// Purpose: Advance native model decisions, recovery and effects until a final response is ready.
// Pattern: Serial decision loop over one prepared execution.
// Usage: Runner.Run calls drive after conversation admission; owned cleanup remains outside the loop.
// Related: internal/agent/run/run.go, internal/agent/run/codemode.go, internal/agent/run/finish.go.
package run

import (
	"context"
	"errors"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

var errEmptyReply = faults.Errorf(diagcatalog.RunEmptyReply)

func (s *execution) drive(ctx context.Context) (resultErr error) {
	var err error
	var draft replyDraft
	if d := s.runner.Delegation; d != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, s.usage.deadline)
		defer d.Close()
		defer cancel()
	}
	defer s.releaseModel()
	defer func() {
		if resultErr != nil && draft.output.bytes() != 0 {
			s.presentation = draft.presentation
			resultErr = errors.Join(resultErr, s.recordReply(ctx, draft.output.text, draft.output.thinking, true))
		}
	}()
	var retry decisionRecovery
	argumentCorrections := 0
	var correctionRevision uint64
	for {
		// Discard stale preparations before readmitting the latest input.
		s.releaseModel()
		if _, err = s.collectCommands(ctx); err != nil {
			return err
		}
		if _, err = s.admitInstructions(ctx); err != nil {
			return err
		}
		if d := s.runner.Delegation; d != nil && d.Pending() && !d.ReserveDecision() {
			if err := s.awaitChildren(ctx); err != nil {
				return err
			}
			continue
		}
		if correctionRevision != s.instructionRevision {
			correctionRevision = s.instructionRevision
			argumentCorrections = 0
		}
		if tail := draft.continuation; tail != nil && tail.revision != s.instructionRevision {
			// The new instruction needs an ordinary tool-enabled decision.
			// Keep the visible draft until that decision produces a validated replacement.
			draft.continuation, draft.truncatedText = nil, false
			retry.corrected = false
		}
		if finished, decisionErr := s.prepareDecision(ctx, draft.output.bytes() != 0); finished || decisionErr != nil {
			return decisionErr
		}
		s.checkpoint.Iteration = s.usage.ToolCalls
		s.checkpoint.ModelCalls = s.usage.ModelCalls
		s.checkpoint.Phase = "decision"
		s.checkpoint.Tool = ""
		if err = s.persist(ctx); err != nil {
			return err
		}
		// Finish journal writes before occupying a generation slot. Keep the
		// full prompt and encoded body out of the queue.
		if err = s.acquireModel(ctx); err != nil {
			return err
		}
		decision, askErr := s.prepareAgentRequest(ctx, draft.continuation)
		var reply modelapi.Response
		if askErr == nil {
			if current, err := s.preparedCurrent(ctx, decision); err != nil {
				return err
			} else if !current {
				continue
			}
			if s.dropOptionalCatalog(decision.prepared.Budget) {
				continue
			}
			if !retry.compacted {
				err := s.compactMemory(ctx, decision.prepared.Budget, nil, func() {
					retry.compacted = true
					decision = decisionRequest{}
					s.releaseModel()
				})
				if err != nil {
					return err
				}
				if retry.compacted {
					// Re-admit changes and measure the committed compacted context.
					continue
				}
			}
			if tail := draft.continuation; tail != nil {
				if !tail.fits(decision.prepared.Budget, s.instructionRevision) {
					return tail.cause
				}
				if err := s.emit(runrecord.Event{Kind: "retry", Text: diagcatalog.Text(diagcatalog.RunContinueAnswer)}); err != nil {
					return err
				}
			}
			reply, askErr = s.askResponse(ctx, decision.request, decision.prepared.Send, &draft)
			decision.prepared.Send = nil
			decision.request.Messages, decision.request.Tools = nil, nil
			retry.compacted = false
		}
		s.releaseModel()
		if askErr != nil {
			if err := s.recoverDecision(ctx, &decision, &draft, &retry, askErr); err != nil {
				return err
			}
			continue
		}
		retry = decisionRecovery{}
		if len(reply.Calls) > 0 {
			if err = s.checkInstructions(ctx, decision.instructionRevision); err != nil {
				var failure *faults.Failure
				if errors.As(err, &failure) && failure.Code == diagcatalog.InstructionChanged {
					if err = s.returnToolFeedback(ctx, reply, "A new user instruction arrived before execution. Nothing in this response executed. Reconsider the candidates using the latest user request.", nil); err != nil {
						return err
					}
					continue
				}
				return err
			}

			calls, problems := s.validateModelCalls(reply.Calls)
			if problems != nil {
				if err := s.rejectInvalidCalls(ctx, reply, problems, argumentCorrections); err != nil {
					return err
				}
				argumentCorrections++
				continue
			}
			argumentCorrections = 0
			callCtx := ctx
			if s.context.webFetchAllowance >= 0 {
				callCtx = toolapi.WithWebFetchDecision(ctx, s.context.webFetchAllowance, s.context.webFetchUserInput)
			}
			err = s.executeModelCalls(callCtx, reply, calls, decision.supplied)
			if err != nil {
				return err
			}

		} else {
			if changed, err := s.continueContext(ctx, reply, decision.supplied); err != nil {
				return err
			} else if changed {
				continue
			}
			if queued, err := s.continueSteered(ctx, reply, decision.supplied); err != nil {
				return err
			} else if queued {
				continue
			}
			if decision.commandRevision != s.commandRevision {
				continue
			}
			if pending, pendingErr := s.pendingCommands(ctx); pendingErr != nil {
				return pendingErr
			} else if pending {
				continue
			}
			if d := s.runner.Delegation; d != nil && d.Pending() {
				if err := s.saveDecision(ctx, reply, decision.supplied); err != nil {
					return err
				}
				if err := s.emit(runrecord.Event{Kind: "progress", Text: reply.Text}); err != nil {
					return err
				}
				if err := s.awaitChildren(ctx); err != nil {
					return err
				}
				continue
			}
			if err := s.finish(ctx, reply, decision.supplied); err != nil {
				return err
			}
			argumentCorrections = 0
			if s.runner.OnAnswer == nil {
				return nil
			}
			s.context.projection.ReleaseObservations()
			decision = decisionRequest{}
			again, err := s.runner.OnAnswer(ctx, s.result.Text)
			if err != nil || !again {
				return err
			}
			s.result.Text = ""
			s.checkpoint.Status = "running"
		}
	}
}
