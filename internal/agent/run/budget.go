// Purpose: Own request counters and enforce model-call and time budgets at decision boundaries.
// Pattern: Request-owned budget policy.
// Usage: The serial decision loop counts model/tools and checks limits before new work.
// Related: internal/agent/run/runner.go, internal/agent/run/report.go, internal/agent/run/usage.go.
package run

import (
	"context"
	"time"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type requestBudget struct {
	ToolCalls, ModelCalls int
	deadline              time.Time
}

func (u *requestBudget) begin(l Limits) {
	if u.deadline.IsZero() {
		u.deadline = time.Now().Add(time.Duration(l.MaxSeconds) * time.Second)
	}
}
func (u *requestBudget) recordTools(n int) {
	u.ToolCalls += n
}

var errTimeBudget = faults.Errorf(diagcatalog.RunExecutionTimeBudgetExhaustedBeforeTheNext)

func (s *execution) checkTimeBudget(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !s.usage.deadline.IsZero() && !time.Now().Before(s.usage.deadline) {
		return errTimeBudget
	}
	return nil
}

var errModelBudget = faults.Errorf(diagcatalog.RunModelCallBudgetExhausted)

func (s *execution) modelCall(ctx context.Context) error {
	if s.usage.ModelCalls >= s.limits.MaxModelCalls {
		return errModelBudget
	}
	if s.runner.AdmitModel != nil {
		admitted, err := s.runner.AdmitModel(ctx)
		if err != nil {
			return err
		}
		if !admitted {
			return errModelBudget
		}
	}
	s.usage.ModelCalls++
	return nil
}

func (s *execution) prepareDecision(ctx context.Context, hasDraft bool) (bool, error) {
	if s.result.Departed {
		s.checkpoint.Status = "answered"
		return true, nil
	}
	if err := s.checkTimeBudget(ctx); err != nil {
		if ctx.Err() != nil || hasDraft {
			return true, err
		}
		return true, s.stopBudget(ctx, err.Error())
	}
	if s.usage.ModelCalls >= s.limits.MaxModelCalls {
		if hasDraft {
			return true, errModelBudget
		}
		return true, s.stopBudget(ctx, "model call budget exhausted")
	}
	return false, nil
}
