// Purpose: Name admission, key protection and distribution failures.
// Pattern: Central diagnostic catalog.
// Usage: Product boundaries format failures with these message templates.
// Related: internal/diagnostics/fault/error.go.
package catalog

const (
	BranchNoTurn              Message = "no completed answer at this position in the active conversation"
	SwarmHandoff              Message = "Use from with a finished task number and no session. Stop active work first."
	SwarmPending              Message = "Choose a pending assignment number from the board."
	SwarmSingleCall           Message = "Use one available tool per decision. While children are active, wait, stop one or assign more work."
	SwarmNeedsWork            Message = "Call delegate with at least one task within the configured batch limit before answering."
	SwarmSession              Message = "omit session for new work. Only reuse an exact session ID previously returned for this parent and mode, once per batch"
	SwarmDuplicate            Message = "each Swarm assignment needs a distinct objective"
	ExecutionSettingsPartial  Message = "session mode saved but the global Swarm limit could not be saved: %w"
	ExecutionSettingsConflict Message = "select exactly one execution mode"
	SwarmDisabled             Message = "enable Swarm in this session before changing swarm_concurrency"
	SwarmConcurrencyRange     Message = "swarm_concurrency must be between 1 and %d"
	SwarmCommandsActive       Message = "Wait for active parent commands to finish before delegating more work"
	SwarmBusy                 Message = "Delegation limit reached. Report remaining gaps without starting more sessions."
	SwarmRepeated             Message = "Already assigned. Inspect prior results. Resume failed work with the returned session ID. Do not repeat completed work."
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
