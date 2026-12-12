// Purpose: Stream composed originals with complete parent and leaf verification before publication.
// Pattern: Bounded original reader preserving canonical reference provenance.
// Usage: API and TUI page projections consume composed Code Mode outputs without complete hydration.
// Related: internal/storage/sqlite/payload_composition_stream.go, internal/storage/sqlite/original.go.
package sqlite

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/storage/content"
	"github.com/keonho-kim/meca/internal/storage/history"
)

func (s *Store) composedOriginal(ctx context.Context, id string, raw, jsonValue bool, reserve func(int) error) (history.Original, error) {
	m := &composedPayloadSource{store: s, id: id}
	if err := s.db.QueryRowContext(ctx, "SELECT raw_bytes,length(body),digest FROM payloads WHERE id=? AND codec=?", id, composedPayloadCodec).Scan(&m.size, &m.stored, &m.digest); err != nil {
		return history.Original{}, err
	}
	if reserve != nil {
		if err := reserve(3*m.stored + 8*content.BlockBytes); err != nil {
			return history.Original{}, err
		}
	}
	stream := func(ctx context.Context, emit func([]byte) error) (err error) {
		reader, err := m.openComposition(ctx)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, reader.Close()) }()
		memory := processmemory.NewPayloadLease()
		defer memory.Close()
		return content.StreamText(ctx, 0, m.size, hex.EncodeToString(m.digest), reader, raw, memory.Resize, emit)
	}
	return history.Original{JSON: jsonValue, Stream: stream}, nil
}
