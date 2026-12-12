// Purpose: Parse checksummed positions and identities for independently verifiable payload blocks.
// Pattern: Immutable content format independent of persistence.
// Usage: SQLite stores this index with a payload and selects only the blocks needed by a reader.
// Related: internal/storage/content/block_encode.go, internal/storage/sqlite/payload_blocks.go.
package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const BlockBytes = 64 << 10
const BlockThreshold = 1 << 20
const blockHeader = 88
const blockEntry = 56

type Block struct {
	RawStart, RawBytes, TextStart, TextBytes, StoredBytes, Codec int
	Digest                                                       [sha256.Size]byte
}

type BlockIndex struct {
	String                                  bool
	RawBytes, TextBytes, TrimStart, TrimEnd int
	Digest                                  [sha256.Size]byte
	Blocks                                  []Block
}

func (index BlockIndex) Marshal() []byte {
	body := make([]byte, blockHeader+blockEntry*len(index.Blocks)+sha256.Size)
	copy(body, "MECABLK1")
	if index.String {
		body[8] = 1
	}
	for i, value := range []int{index.RawBytes, index.TextBytes, index.TrimStart, index.TrimEnd} {
		binary.LittleEndian.PutUint64(body[16+8*i:], uint64(value))
	}
	copy(body[48:80], index.Digest[:])
	binary.LittleEndian.PutUint64(body[80:], uint64(len(index.Blocks)))
	for i, block := range index.Blocks {
		entry := body[blockHeader+i*blockEntry:]
		for j, value := range []int{block.RawStart, block.RawBytes, block.TextStart, block.TextBytes, block.StoredBytes, block.Codec} {
			binary.LittleEndian.PutUint32(entry[4*j:], uint32(value))
		}
		copy(entry[24:56], block.Digest[:])
	}
	digest := sha256.Sum256(body[:len(body)-sha256.Size])
	copy(body[len(body)-sha256.Size:], digest[:])
	return body
}

func ParseBlockIndex(body []byte, size int, digest []byte) (BlockIndex, error) {
	invalid := func() (BlockIndex, error) {
		return BlockIndex{}, fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
	}
	if len(body) < blockHeader+sha256.Size || len(body) > (MaxBytes/BlockBytes+1)*blockEntry+blockHeader+sha256.Size || string(body[:8]) != "MECABLK1" || body[8] > 1 {
		return invalid()
	}
	sum := sha256.Sum256(body[:len(body)-sha256.Size])
	if !bytes.Equal(sum[:], body[len(body)-sha256.Size:]) || !bytes.Equal(body[48:80], digest) || len(digest) != sha256.Size {
		return invalid()
	}
	values := [5]int{}
	for i := range 4 {
		value := binary.LittleEndian.Uint64(body[16+8*i:])
		if value > MaxBytes {
			return invalid()
		}
		values[i] = int(value)
	}
	count := binary.LittleEndian.Uint64(body[80:])
	if size < 1 || values[0] != size || count == 0 || count > MaxBytes/BlockBytes+1 || len(body) != blockHeader+int(count)*blockEntry+sha256.Size {
		return invalid()
	}
	index := BlockIndex{String: body[8] == 1, RawBytes: size, TextBytes: values[1], TrimStart: values[2], TrimEnd: values[3], Blocks: make([]Block, int(count))}
	copy(index.Digest[:], digest)
	raw, text := 0, 0
	for i := range index.Blocks {
		entry := body[blockHeader+i*blockEntry:]
		v := [6]int{}
		for j := range v {
			v[j] = int(binary.LittleEndian.Uint32(entry[4*j:]))
		}
		block := Block{RawStart: v[0], RawBytes: v[1], TextStart: v[2], TextBytes: v[3], StoredBytes: v[4], Codec: v[5]}
		copy(block.Digest[:], entry[24:56])
		if block.RawStart != raw || block.TextStart != text || block.RawBytes < 1 || block.RawBytes > BlockBytes || block.TextBytes < 0 || block.TextBytes > block.RawBytes || block.StoredBytes < 1 || block.StoredBytes > block.RawBytes || block.Codec != 0 && block.Codec != 2 {
			return invalid()
		}
		index.Blocks[i] = block
		raw += block.RawBytes
		text += block.TextBytes
	}
	if index.String {
		raw += 2
	}
	if raw != size || text != index.TextBytes || index.TrimStart > index.TrimEnd || index.TrimEnd > text {
		return invalid()
	}
	return index, nil
}

func (b Block) ID() string { return hex.EncodeToString(b.Digest[:]) }
