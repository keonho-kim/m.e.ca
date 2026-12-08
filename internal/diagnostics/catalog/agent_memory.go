// Purpose: Name failures at saved-memory and working-context boundaries.
// Pattern: Declarative diagnostic catalog.
// Usage: Agent memory tools and SQLite search return classified product errors.
// Related: internal/agent/memory/tools.go, internal/storage/sqlite/memory_search.go.
package catalog

const (
	MemoryToolUnavailable        Message = "saved conversation memory is unavailable"
	MemorySearchInvalid          Message = "memory search requires text, a valid cursor, and 1-20 results"
	MemoryIndexTargetInvalid     Message = "saved-memory index target is not a regular file"
	MemoryIndexFormatUnsupported Message = "unsupported saved-memory index format: %d"
	MemoryIndexCursorInvalid     Message = "saved-memory index cursor did not advance"
	MemoryPassageInvalid         Message = "invalid memory passage bounds"
	MemoryPassageOffsetInvalid   Message = "memory passage offset must be within the source at a UTF-8 boundary"
	MemoryPassageLimitTooSmall   Message = "memory passage limit must fit the next UTF-8 character"
	MemoryPassageSourceInvalid   Message = "memory index references an invalid source offset"
	MemoryPassageAdvanceInvalid  Message = "memory passage did not advance"
	ContextReleaseInvalid        Message = "release_context requires message_ids"
	ContextReleaseStale          Message = "context result is no longer eligible: %s"
	ContextReleaseDuplicate      Message = "duplicate context result: %s"
	ContextReleaseBoundary       Message = "invalid context release boundary"
)
