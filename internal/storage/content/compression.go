// Purpose: Reuse synchronous Zstandard resources independently of the persistence backend.
// Pattern: Caller-owned codec lifecycle with serialized access.
// Usage: A session store owns one Codec and calls Close after its users stop.
// Related: internal/storage/content/payload.go, internal/storage/sqlite/store.go.
package content

import (
	"bytes"

	"sync"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/klauspost/compress/zstd"
)

type Codec struct {
	mu      sync.Mutex
	encoder *zstd.Encoder
	decoder *zstd.Decoder
	buffer  []byte
	closed  bool
}

const payloadWindowBytes = 128 * 1024

func (c *Codec) Encode(raw []byte) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, faults.Errorf(diagcatalog.ContentPayloadCodecIsClosed)
	}
	if c.encoder == nil {
		encoder, err := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1), zstd.WithWindowSize(payloadWindowBytes), zstd.WithEncoderLevel(zstd.SpeedFastest))
		if err != nil {
			return nil, err
		}
		c.encoder = encoder
	}
	compressed := c.encoder.EncodeAll(raw, c.buffer[:0])
	if cap(compressed) <= 256*1024 {
		c.buffer = compressed[:0]
		return bytes.Clone(compressed), nil
	}
	return compressed, nil
}

func (c *Codec) decode(body []byte, size int, output []byte) ([]byte, error) {
	if err := checkFrameLength(body, size); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	decoder, err := c.decoderLocked()
	if err != nil {
		return nil, err
	}
	if cap(output) < size {
		output = make([]byte, 0, size)
	}
	return decoder.DecodeAll(body, output[:0])
}

// decoderLocked requires the codec mutex; bulk and streaming reads share one resource owner.
func (c *Codec) decoderLocked() (*zstd.Decoder, error) {
	if c.closed {
		return nil, faults.Errorf(diagcatalog.ContentPayloadCodecIsClosed)
	}
	if c.decoder == nil {
		decoder, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(MaxBytes), zstd.WithDecodeAllCapLimit(true))
		if err != nil {
			return nil, err
		}
		c.decoder = decoder
	}
	return c.decoder, nil
}

func checkFrameLength(body []byte, size int) error {
	var header zstd.Header
	if err := header.Decode(body); err != nil {
		return err
	}
	if size < 1 || size > MaxBytes || !header.HasFCS || header.FrameContentSize != uint64(size) {
		return faults.Errorf(diagcatalog.ContentInvalidStoredPayloadFrameLength)
	}
	return nil
}

func (c *Codec) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.buffer = nil
	var err error
	if c.encoder != nil {
		err = c.encoder.Close()
		c.encoder = nil
	}
	if c.decoder != nil {
		c.decoder.Close()
		c.decoder = nil
	}
	return err
}
