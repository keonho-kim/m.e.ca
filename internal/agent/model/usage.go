// Purpose: Represent and aggregate provider-reported tokens and optional actual USD charges.
// Pattern: Simple Module.
// Usage: Provider events, agent accounting and terminal snapshots share TokenUsage.
// Related: internal/provider/protocol/chunk.go, internal/agent/run/usage.go.
package model

import (
	"math"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const MaxCallTokens int64 = 1 << 40

type TokenUsage struct {
	// Session-only timing comes from settled root checkpoints, never from wire counts.
	TimedOutput int64    `json:"-"`
	TimedMillis int64    `json:"-"`
	CacheRead   int64    `json:"cache_read,omitempty"`
	CacheWrite  int64    `json:"cache_write,omitempty"`
	Input       int64    `json:"input"`
	Output      int64    `json:"output"`
	CostPartial bool     `json:"cost_partial,omitempty"`
	Cost        *float64 `json:"cost,omitempty"`
}

func (u TokenUsage) SessionTPS() *float64 {
	if u.TimedMillis <= 0 {
		return nil
	}
	return new(float64(u.TimedOutput) * 1000 / float64(u.TimedMillis))
}

// Equal compares received values, preserving absent cost versus reported zero.
func (u TokenUsage) Equal(other TokenUsage) bool {
	return u.CostPartial == other.CostPartial && u.CacheRead == other.CacheRead && u.CacheWrite == other.CacheWrite && u.Input == other.Input && u.Output == other.Output &&
		(u.Cost == nil && other.Cost == nil || u.Cost != nil && other.Cost != nil && *u.Cost == *other.Cost)
}

func (u TokenUsage) Check() error {
	if err := u.CheckTotals(); err != nil {
		return err
	}
	if u.CostPartial || u.Input > MaxCallTokens || u.Output > MaxCallTokens {
		return faults.Errorf(diagcatalog.ModelInvalidPerCallTokenUsage)
	}
	return nil
}

// CheckTotals validates accumulated measurements without applying per-call token bounds.
func (u TokenUsage) CheckTotals() error {
	if u.Input < 0 || u.Output < 0 || u.CacheRead < 0 || u.CacheWrite < 0 || u.CacheRead > u.Input || u.CacheWrite > u.Input-u.CacheRead {
		return faults.Errorf(diagcatalog.ModelInvalidTokenUsage)
	}
	if u.Cost != nil && (*u.Cost < 0 || math.IsNaN(*u.Cost) || math.IsInf(*u.Cost, 0)) {
		return faults.Errorf(diagcatalog.ModelInvalidProviderReportedCost)
	}
	return nil
}

// Clone detaches the optional charge from a producer's mutable snapshot.
func (u TokenUsage) Clone() TokenUsage {
	if u.Cost != nil {
		u.Cost = new(*u.Cost)
	}
	return u
}

// Add sums only received measurements; missing cost remains distinct from a reported zero.
func (u TokenUsage) Add(other TokenUsage) TokenUsage {
	u.CostPartial = u.CostPartial || other.CostPartial ||
		(u.Cost != nil && other.Cost == nil && (other.Input > 0 || other.Output > 0)) ||
		(other.Cost != nil && u.Cost == nil && (u.Input > 0 || u.Output > 0))
	u.CacheRead += other.CacheRead
	u.CacheWrite += other.CacheWrite
	u.TimedOutput += other.TimedOutput
	u.TimedMillis += other.TimedMillis
	u.Input += other.Input
	u.Output += other.Output
	if other.Cost != nil {
		cost := *other.Cost
		if u.Cost != nil {
			cost += *u.Cost
		}
		u.Cost = new(cost)
	} else {
		u = u.Clone()
	}
	return u
}
