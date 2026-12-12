// Purpose: Describe a selected original field with explicit streaming and resource ownership.
// Pattern: Consumer-owned read contract.
// Usage: TUI and API readers borrow originals from SQLite without hydrating complete events.
// Related: internal/storage/sqlite/original.go, internal/commands/server/detail.go.
package history

import (
	"context"

	"github.com/keonho-kim/meca/internal/agent/record"
)

type OriginalField uint8

const (
	OriginalText OriginalField = iota
	OriginalThinking
	OriginalArguments
	OriginalOutput
	OriginalChanges
)

type OriginalSource struct {
	HistorySequence int64
	Tool            record.EventReference
	Field           OriginalField
}

// Close returns the original's read lease. Stream callbacks remain provisional until success.
type Original struct {
	JSON   bool
	Stream func(context.Context, func([]byte) error) error
	Close  func() error
}

type OriginalReader interface {
	OpenOriginal(context.Context, OriginalSource, func(int) error) (Original, bool, error)
}
