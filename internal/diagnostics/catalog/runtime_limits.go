// Purpose: Name admission, key protection and distribution failures.
// Pattern: Central diagnostic catalog.
// Usage: Product boundaries format failures with these message templates.
// Related: internal/diagnostics/fault/error.go.
package catalog

const (
	BranchNoTurn           Message = "no completed answer at this position in the active conversation"
	SwarmUnavailable       Message = "delegation unavailable"
	SwarmDependency        Message = "each dependency must be an earlier task"
	KeyringUnavailable     Message = "OS keyring unavailable or MECA private key missing"
	KeyringWrite           Message = "cannot save MECA private key in OS keyring"
	SwarmStale             Message = "stale child completion"
	RunRepeatedTool        Message = "repeated tool calls returned the same result without progress"
	ProviderCooldown       Message = "provider cooldown exceeds five minutes"
	ProviderExcessiveDelay Message = "provider requested a wait of %s: %w"
	UpgradeSigningKey      Message = "invalid release verification key"
	UpgradeSignature       Message = "invalid release signature"
	UpgradeSpace           Message = "upgrade needs 1 GiB free in %s: %w"
)
