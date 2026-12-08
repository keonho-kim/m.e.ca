// Purpose: Stream large local message text from verified payloads without full source hydration.
// Pattern: Bounded SQLite-to-content adapter.
// Usage: Saved-memory indexing and range reads use this path for large local messages.
// Related: internal/storage/sqlite/memory_index.go, internal/storage/sqlite/memory_search.go, internal/storage/content/stream_text.go.
package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"unicode"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/storage/content"
)

const largeMemoryTextBytes = 1 << 20

type largeMemorySource struct {
	store               *Store
	id, role            string
	codec, size, stored int
	digest              []byte
	raw                 bool
}

func (s *Store) largeMemorySource(ctx context.Context, sequence int64) (*largeMemorySource, error) {
	if s.room != nil {
		return nil, nil // Private Team references retain their existing provenance path.
	}
	var role string
	var contentBytes, bodyBytes int
	err := s.db.QueryRowContext(ctx, `SELECT m.role,m.content_bytes,length(m.body) FROM timeline t
JOIN messages m ON t.kind='message' AND m.sequence=t.source_sequence WHERE t.sequence=?`, sequence).Scan(&role, &contentBytes, &bodyBytes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if contentBytes < largeMemoryTextBytes || bodyBytes > largeMemoryTextBytes || role != "user" && role != "assistant" && role != "tool" {
		return nil, nil
	}
	var body, refs []byte
	if err := s.db.QueryRowContext(ctx, `SELECT m.body,m.refs FROM timeline t JOIN messages m
ON t.kind='message' AND m.sequence=t.source_sequence WHERE t.sequence=?`, sequence).Scan(&body, &refs); err != nil {
		return nil, err
	}
	var envelope struct {
		Incomplete           bool `json:"incomplete"`
		TransientObservation bool `json:"transient_observation"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, err
	}
	if envelope.TransientObservation {
		return nil, nil
	}
	_, reference, err := content.TextSource(body, refs)
	if err != nil {
		return nil, err
	}
	if reference == "" {
		return nil, nil
	}
	id, raw := content.Reference(reference)
	result := &largeMemorySource{store: s, id: id, role: role, raw: raw}
	if envelope.Incomplete && role != "tool" {
		result.role = "unfinished_assistant_draft"
	} else if role == "tool" {
		result.role = "observation"
	}
	if err := s.db.QueryRowContext(ctx, "SELECT codec,raw_bytes,length(body),digest FROM payloads WHERE id=?", id).
		Scan(&result.codec, &result.size, &result.stored, &result.digest); err != nil {
		return nil, err
	}
	if result.codec < 0 || result.codec > 2 && (result.codec != composedPayloadCodec || result.stored > 1<<20) {
		return nil, nil
	}
	return result, nil
}

func (m *largeMemorySource) stream(ctx context.Context, emit func([]byte) error) (trimmed int, err error) {
	started := false
	position := 0
	accept := func(piece []byte) error {
		if !started {
			piece = bytes.TrimLeftFunc(piece, unicode.IsSpace)
			if len(piece) == 0 {
				return nil
			}
			started = true
		}
		if err := emit(piece); err != nil {
			return err
		}
		if end := bytes.TrimRightFunc(piece, unicode.IsSpace); len(end) > 0 {
			trimmed = position + len(end)
		}
		position += len(piece)
		return nil
	}
	var reader io.Reader = &payloadChunks{ctx: ctx, store: m.store, id: m.id, size: m.stored}
	codec := m.codec
	if codec == composedPayloadCodec {
		composed, err := m.openComposition(ctx)
		if err != nil {
			return 0, err
		}
		defer func() { err = errors.Join(err, composed.Close()) }()
		reader, codec = composed, 0
	}
	lease := processmemory.NewPayloadLease()
	defer lease.Close()
	err = content.StreamText(ctx, codec, m.size, hex.EncodeToString(m.digest), reader, m.raw, lease.Resize, accept)
	return trimmed, err
}

func (s *Store) nextLargeMemorySource(ctx context.Context, after, through int64) (int64, error) {
	if s.room != nil {
		return 0, nil
	}
	var sequence int64
	err := s.db.QueryRowContext(ctx, `SELECT t.sequence FROM timeline t JOIN messages m
ON t.kind='message' AND m.sequence=t.source_sequence WHERE t.sequence>? AND t.sequence<=?
AND m.role IN ('user','assistant','tool') AND m.content_bytes>=? AND NOT (`+transientObservationSQL+`)
ORDER BY t.sequence LIMIT 1`, after, through, largeMemoryTextBytes).Scan(&sequence)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return sequence, err
}

func alignedMemoryEnd(text string, end int) int {
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end--
	}
	return end
}
