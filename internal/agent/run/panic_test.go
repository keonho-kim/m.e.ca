// Purpose: Preserve uncertain tool effects and private panic handling at the execution boundary.
// Pattern: Tool failure contract test.
// Usage: go test ./internal/agent/run -run TestToolPanic.
// Related: internal/agent/run/execute.go, internal/diagnostics/fault/panic.go.
package run

import (
	"context"
	"strings"
	"testing"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type panicOperation struct{}

func (panicOperation) Preparation() toolapi.Preparation { return toolapi.Preparation{} }
func (panicOperation) Execute(context.Context) (toolapi.Result, error) {
	panic("private-panic-value")
}

func TestToolPanicPreservesUncertainExecution(t *testing.T) {
	value, err := executePrepared(t.Context(), &readyExecution{operation: panicOperation{}})
	if !fault.IsPanic(err) || !value.Started || !value.Failed || value.Failure == nil {
		t.Fatal(value, err)
	}
	if strings.Contains(err.Error(), "private-panic-value") || strings.Contains(value.Failure.Error(), "private-panic-value") {
		t.Fatal("panic content escaped the failure boundary")
	}
}
