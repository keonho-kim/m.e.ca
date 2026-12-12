// Purpose: Restore only the UTF-8 text prefix needed by a history preview.
// Pattern: Bounded indexed payload projection.
// Usage: readTextPrefix selects verified blocks while the caller owns retained preview accounting.
// Related: internal/storage/sqlite/text_prefix.go, internal/storage/sqlite/payload_blocks.go.
package sqlite

import (
	"context"
	"unicode/utf8"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/processmemory"
)

func (s *Store) blockTextPrefix(ctx context.Context, id string, budget *readBudget, limit int, raw bool) (string, bool, error) {
	memory := processmemory.NewPayloadLease()
	defer memory.Close()
	payload, err := s.blockMetadata(ctx, id, memory.Resize)
	if err != nil {
		return "", false, err
	}
	if !raw && !payload.index.String {
		return "", false, fault.Errorf(diag.ContentStoredTextMustBeAJSONString)
	}
	size := payload.index.TextBytes
	if raw {
		size = payload.index.RawBytes
	}
	take := min(size, limit+utf8.UTFMax)
	if err := budget.take(take); err != nil {
		return "", false, err
	}
	body := make([]byte, take)
	if _, err := payload.readAt(ctx, body, 0, raw); err != nil {
		return "", false, err
	}
	end := min(limit, len(body))
	for end > 0 && end < len(body) && !utf8.RuneStart(body[end]) {
		end--
	}
	return string(body[:end]), end < size, nil
}
