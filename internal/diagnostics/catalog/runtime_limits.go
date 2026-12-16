// Purpose: Name admission, key protection and distribution failures.
// Pattern: Central diagnostic catalog.
// Usage: Product boundaries format failures with these message templates.
// Related: internal/diagnostics/fault/error.go.
package catalog

const (
	BranchNoTurn              Message = "no completed answer at this position in the active conversation"
	SwarmNoReports            Message = "none of %d Swarm assignments completed. Inspect the failed reports and any partial effects before retrying"
	SwarmSingleCall           Message = "Use one call to delegate or codemode. Put all tasks in one delegate batch."
	SwarmNeedsWork            Message = "Start at least two distinct child sessions before answering. Call delegate once with 2-8 tasks."
	SwarmSession              Message = "omit session for new work. Only reuse an exact session ID previously returned for this parent and mode, once per batch"
	SwarmDuplicate            Message = "each Swarm assignment needs a distinct objective"
	ExecutionSettingsPartial  Message = "session mode saved but the global Swarm limit could not be saved: %w"
	ExecutionSettingsConflict Message = "edit Team while Swarm is off and concurrency while Swarm is on"
	SwarmDisabled             Message = "enable Swarm in this session before changing swarm_concurrency"
	SwarmConcurrencyRange     Message = "swarm_concurrency must be between 1 and %d"
	SwarmBusy                 Message = "Swarm already delegated this request. Report the results without starting more sessions"
	SwarmIncomplete           Message = "fewer than two child sessions started. Inspect the reports for partial work"
	SwarmUnavailable          Message = "delegation unavailable"
	SwarmDependency           Message = "each dependency must be an earlier task"
	KeyringUnavailable        Message = "OS keyring unavailable or MECA private key missing"
	KeyringWrite              Message = "cannot save MECA private key in OS keyring"
	SwarmStale                Message = "stale child completion"
	RunRepeatedTool           Message = "repeated tool calls returned the same result without progress"
	ProviderCooldown          Message = "provider cooldown exceeds five minutes"
	ProviderExcessiveDelay    Message = "provider requested a wait of %s: %w"
	UpgradeSigningKey         Message = "invalid release verification key"
	UpgradeSignature          Message = "invalid release signature"
	UpgradeSpace              Message = "upgrade needs 1 GiB free in %s: %w"
)
