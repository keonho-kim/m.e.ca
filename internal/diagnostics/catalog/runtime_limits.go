// Purpose: Name admission, key protection and distribution failures.
// Pattern: Central diagnostic catalog.
// Usage: Product boundaries format failures with these message templates.
// Related: internal/diagnostics/fault/error.go.
package catalog

const (
	ToolCorrectArguments      Message = "Correct the reported fields together before retrying."
	InvalidWaitSelector       Message = "Select exactly one wait target with path, member or positive work_ref."
	InvalidFileOffset         Message = "Use the returned next_offset at a UTF-8 boundary."
	StaleReadRevision         Message = "File changed since read_file. Read the current revision before editing."
	MissingTeamWork           Message = "There is no work to release. Claim paths with set_work before finishing."
	TeamInvalidDependency     Message = "Work %d is unknown or yours. Current peer work numbers: %s. Use only the number of the required input."
	TeamNoDependency          Message = "Work %d is unknown or yours. No peer has active work. Inspect available files or ask the peer for a handoff instead of retrying wait."
	TeamDependencyCycle       Message = "Waiting on work %d would create a cycle. Complete or release your own contribution first."
	TeamDependencyPending     Message = "Work %d is %s. For failed inputs, inspect the handoff and declare fresh work without that dependency before continuing."
	TeamWaitRunning           Message = "Settle your active commands before waiting or releasing work."
	TeamWorkFinish            Message = "No matching active claim. Call finish_work only after acquiring work. Do not change the status of released work."
	BranchNoTurn              Message = "no completed answer at this position in the active conversation"
	SwarmPending              Message = "Choose a pending assignment number from the board."
	SwarmSingleCall           Message = "Use one available tool per decision. Use codemode for independent files or wait for child reports."
	SwarmNeedsWork            Message = "Call delegate with at least one task within the configured batch limit before answering."
	ExecutionSettingsPartial  Message = "session mode saved but the global Swarm limit could not be saved: %w"
	ExecutionSettingsConflict Message = "select exactly one execution mode"
	SwarmDisabled             Message = "enable Swarm in this session before changing swarm_concurrency"
	SwarmConcurrencyRange     Message = "swarm_concurrency must be between 1 and %d"
	SwarmPathOwned            Message = "Assignment %d owns this path. Work outside its scope or wait for completion."
	SwarmProjectUnavailable   Message = "project directory unavailable"
	SwarmInvalidDirectory     Message = "use a direct, non-sensitive project directory"
	SwarmAwaitChildren        Message = "Wait for children before using unrestricted commands or external tools. Use direct file tools for shared files."
	SwarmCommandsActive       Message = "Wait for active parent commands to finish before delegating more work"
	SwarmBusy                 Message = "Delegation limit reached. Report remaining gaps without starting more sessions."
	SwarmUnavailable          Message = "delegation unavailable"
	KeyringUnavailable        Message = "OS keyring unavailable or MECA private key missing"
	KeyringWrite              Message = "cannot save MECA private key in OS keyring"
	SwarmStale                Message = "stale child completion"
	RunRepeatedInvalidCall    Message = "repeated invalid tool call without progress: %s"
	RunRepeatedTool           Message = "repeated tool calls returned the same result without progress"
	ProviderCooldown          Message = "provider cooldown exceeds five minutes"
	ProviderExcessiveDelay    Message = "provider requested a wait of %s: %w"
	UpgradeSigningKey         Message = "invalid release verification key"
	UpgradeSignature          Message = "invalid release signature"
	UpgradeSpace              Message = "upgrade needs 1 GiB free in %s: %w"
)
