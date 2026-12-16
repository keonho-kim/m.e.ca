// Purpose: Bind shared mutation reservations to the queued command's actual owned lifetime.
// Pattern: Process admission callback with effect-boundary checks.
// Usage: Executor.Prepare installs this callback on one concrete local shell operation.
// Related: internal/tools/team/executor.go, internal/tools/team/admission.go, internal/tools/local/command_operation.go.
package team

import "context"

func (e *Executor) checkCommandOutputs(outputs []string) error {
	if len(outputs) == 0 {
		return nil
	}
	targets, err := e.canonicalPaths(outputs, false)
	if err != nil {
		return err
	}
	return e.Peer.CheckWork(targets)
}

func (op *localOperation) admitCommand(ctx context.Context) (func(), error) {
	e := op.executor
	held, err := e.reservePaths(ctx, op.call, op.paths, true)
	if err != nil {
		return nil, err
	}
	if err := e.Peer.CheckUserDecision(); err != nil {
		return held.Release, err
	}
	return held.Release, e.Peer.CheckWork(op.paths)
}
