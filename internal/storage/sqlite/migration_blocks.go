// Purpose: Upgrade existing independent large originals to the current indexed block format atomically.
// Pattern: Explicit schema revision inside the upgrade transaction.
// Usage: meca upgrade applies this revision; ordinary database opens never rewrite originals.
// Related: internal/storage/sqlite/migration_revisions.go, internal/storage/sqlite/payload_blocks.go.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"io"

	"github.com/keonho-kim/meca/internal/processmemory"
	"github.com/keonho-kim/meca/internal/storage/content"
)

func migratePayloadBlocks(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, payloadBlocksTableV29); err != nil {
		return err
	}
	var codec content.Codec
	defer codec.Close()
	var after int64
	for {
		var id int64
		var kind, size, stored int
		var digest []byte
		err := tx.QueryRowContext(ctx, "SELECT id,codec,raw_bytes,length(body),digest FROM payloads WHERE id>? AND raw_bytes>=? AND codec IN (0,1,2) ORDER BY id LIMIT 1", after, content.BlockThreshold).Scan(&id, &kind, &size, &stored, &digest)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := migrateBlockedPayload(ctx, tx, &codec, id, kind, size, stored, digest); err != nil {
			return err
		}
		after = id
	}
}

func migrateBlockedPayload(ctx context.Context, tx *sql.Tx, codec *content.Codec, id int64, kind, size, stored int, digest []byte) (err error) {
	workspace := processmemory.NewPayloadLease()
	defer workspace.Close()
	if err := workspace.Resize(2 << 20); err != nil {
		return err
	}
	decoderMemory := processmemory.NewPayloadLease()
	defer decoderMemory.Close()
	reader := &migrationPayloadReader{ctx: ctx, tx: tx, id: id, size: stored}
	decoded, closeDecoded, err := content.OpenDecodedPayload(kind, size, reader, decoderMemory.Resize)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeDecoded()) }()
	statement, err := tx.PrepareContext(ctx, "INSERT INTO payload_blocks(payload_id,ordinal,body) VALUES(?,?,?)")
	if err != nil {
		return err
	}
	defer statement.Close()
	index, err := codec.WriteBlocks(ctx, decoded, size, digest, func(ordinal int, body []byte) error {
		_, err := statement.ExecContext(ctx, id, ordinal, body)
		return err
	})
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE payloads SET codec=?,body=? WHERE id=?", blockedPayloadCodec, index.Marshal(), id); err != nil {
		return err
	}
	return readBlockManifest(ctx, tx, id, size, digest, index.Marshal())
}

type migrationPayloadReader struct {
	ctx          context.Context
	tx           *sql.Tx
	id           int64
	size, offset int
	buffer       []byte
}

func (r *migrationPayloadReader) Read(out []byte) (int, error) {
	if len(r.buffer) == 0 {
		if r.offset >= r.size {
			return 0, io.EOF
		}
		if err := r.tx.QueryRowContext(r.ctx, "SELECT substr(body,?,?) FROM payloads WHERE id=?", r.offset+1, min(64<<10, r.size-r.offset), r.id).Scan(&r.buffer); err != nil {
			return 0, err
		}
		if len(r.buffer) == 0 {
			return 0, io.ErrUnexpectedEOF
		}
		r.offset += len(r.buffer)
	}
	n := copy(out, r.buffer)
	r.buffer = r.buffer[n:]
	return n, nil
}
