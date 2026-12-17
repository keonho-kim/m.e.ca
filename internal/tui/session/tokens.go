// Purpose: Project current measurements and committed token and charge totals without duplication.
// Pattern: Presentation projection.
// Usage: The terminal loop samples the running meter and settles it when the worker joins.
// Related: internal/tui/session/runtime_events.go, internal/tui/view/tokens.go.
package session

import (
	"time"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/usage"
)

// Live figures are always relative to the settled balance at request start.
func (c *chatState) sampleUsage() bool {
	if c.meter == nil || time.Now().Before(c.refreshAfter) {
		return false
	}
	c.measurements = c.meter.Snapshot(false).WithSession(c.tokenTotal)
	c.refreshAfter = time.Now().Add(usage.RefreshInterval)
	return true
}

func (c *chatState) displayTokens() modelapi.TokenUsage {
	if c.meter != nil && c.measurements.SessionUsage != nil {
		return *c.measurements.SessionUsage
	}
	return c.tokenTotal
}

func (c *chatState) finishUsage() {
	if c.meter == nil {
		return
	}
	c.measurements = c.meter.Snapshot(true).WithSession(c.tokenTotal)
	c.tokenTotal = c.displayTokens()
	c.meter = nil
}
