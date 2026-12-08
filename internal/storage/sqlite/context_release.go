// Purpose: Restore durably released working-context results after compaction.
// Pattern: Bounded journal projection.
// Usage: Run restoration reads successful release operations after its memory boundary.
// Related: internal/agent/run/context_release.go, internal/storage/sqlite/events.go.
package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/agent/memory"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func (s *Store) ContextReleaseIDs(ctx context.Context, session string, after int64) (ids []string, err error) {
	if err := s.checkSession(session); err != nil {
		return nil, err
	}
	if after < 0 {
		return nil, fault.New(diag.InvalidArgument, diag.ContextReleaseBoundary)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT message_id FROM context_releases WHERE timeline_sequence>? ORDER BY timeline_sequence`, after)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func releaseMessageIDs(event *runrecord.Event) ([]string, error) {
	if event == nil || event.Kind != "tool_succeeded" || event.Operation == nil || event.Operation.Name != memory.ReleaseTool {
		return nil, nil
	}
	if event.Call == nil || event.Call.Name != memory.ReleaseTool {
		return nil, fault.New(diag.IntegrityFailed, diag.ContextReleaseInvalid)
	}
	var input struct {
		MessageIDs []string `json:"message_ids"`
	}
	if err := json.Unmarshal(event.Call.Arguments, &input); err != nil {
		return nil, err
	}
	if len(input.MessageIDs) < 1 || len(input.MessageIDs) > 16 {
		return nil, fault.New(diag.InvalidArgument, diag.ContextReleaseInvalid)
	}
	seen := make(map[string]bool, len(input.MessageIDs))
	for _, id := range input.MessageIDs {
		if len(id) < 1 || len(id) > 128 || !utf8.ValidString(id) || strings.ContainsRune(id, 0) || seen[id] {
			return nil, fault.New(diag.InvalidArgument, diag.ContextReleaseInvalid)
		}
		seen[id] = true
	}
	return input.MessageIDs, nil
}
