// Purpose: Define bounded searches and source references for saved agent experience.
// Pattern: Consumer-owned persistence contract.
// Usage: The agent runtime requests memory pages from the selected session store.
// Related: internal/storage/sqlite/memory_search.go, internal/agent/run/context_tools.go.
package memory

import "context"

const ReleasedResult = "[Result released from working context; original remains in saved conversation memory.]"

type Match struct {
	Sequence int64  `json:"sequence"`
	Offset   int    `json:"offset"`
	Role     string `json:"role"`
	Excerpt  string `json:"excerpt"`
}

type Page struct {
	Matches  []Match `json:"matches"`
	Cursor   int64   `json:"cursor,omitempty"`
	Complete bool    `json:"complete"`
}

type Passage struct {
	Sequence int64  `json:"sequence"`
	Role     string `json:"role"`
	Text     string `json:"text"`
	Offset   int    `json:"offset"`
	Next     int    `json:"next,omitempty"`
}

type Reader interface {
	SearchMemory(context.Context, string, string, int64, int, func(string, int, int) (string, error)) (Page, error)
	ReadMemory(context.Context, string, int64, int, int, func(string, int, int) (string, error)) (Passage, error)
}
