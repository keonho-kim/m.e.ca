// Purpose: Stream verified payload blocks with bounded batched SQL reads outside callback execution.
// Pattern: Reader-owned batch and decoding scratch.
// Usage: Index construction, original views and full restoration share this serial stream.
// Related: internal/storage/sqlite/payload_blocks.go, internal/storage/content/block_read.go.
package sqlite

import (
	"context"
	"errors"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/storage/content"
)

func (p *blockPayload) stream(ctx context.Context, raw bool, emit func([]byte) error) error {
	var packed [4]blockBuffer
	var decoded []byte
	start, count := -1, 0
	load := func(ordinal int) ([]byte, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if ordinal < start || ordinal >= start+count {
			start, count = ordinal, 0
			end := min(len(p.index.Blocks), start+len(packed))
			rows, err := p.store.db.QueryContext(ctx, "SELECT ordinal,CASE WHEN length(body)<=? THEN body END FROM payload_blocks WHERE payload_id=? AND ordinal>=? AND ordinal<? ORDER BY ordinal", content.BlockBytes, p.id, start, end)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var index int
				if count >= end-start {
					err = fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
					break
				}
				if err = rows.Scan(&index, &packed[count]); err != nil {
					break
				}
				if index != start+count || len(packed[count]) != p.index.Blocks[index].StoredBytes {
					err = fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
					break
				}
				count++
			}
			err = errors.Join(err, rows.Err(), rows.Close())
			if err != nil {
				return nil, err
			}
			if count != end-start {
				return nil, fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
			}
		}
		block := p.index.Blocks[ordinal]
		body, err := p.store.codec.DecodeBlock(block.Codec, block.RawBytes, block.ID(), packed[ordinal-start], decoded)
		if err == nil {
			decoded = body
		}
		return body, err
	}
	return p.index.Stream(raw, load, emit)
}
