// Purpose: Verify streamed text with a request-owned decoder that never holds a codec lock across I/O.
// Pattern: Scoped streaming integrity and memory-admission boundary.
// Usage: SQLite visible previews lend chunked payload readers to StreamTextPrefix.
// Related: internal/storage/content/prefix_reader.go, internal/storage/sqlite/text_prefix.go.
package content

import (
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"io"

	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/klauspost/compress/zstd"
)

const PreviewScratchBytes = 4*payloadWindowBytes + 64<<10

func StreamTextPrefix(ctx context.Context, codec, size int, id string, reader io.Reader, limit int, raw bool, reserve func(int) error) (text string, clipped bool, err error) {
	if size < 1 || size > MaxBytes || limit < 1 {
		return "", false, faults.Errorf(diagcatalog.ContentInvalidStoredTextLengthOrPreviewLimit)
	}
	decoded, closeDecoded, err := openTextStream(codec, size, reader, reserve, 0)
	if err != nil {
		return "", false, err
	}
	defer func() { err = errors.Join(err, closeDecoded()) }()
	return readProjection(ctx, decoded, size, id, limit, raw)
}

// OpenDecodedPayload lends a bounded decoder to callers that verify the complete source themselves.
func OpenDecodedPayload(codec, size int, source io.Reader, reserve func(int) error) (io.Reader, func() error, error) {
	return openTextStream(codec, size, source, reserve, 0)
}

func openTextStream(codec, size int, reader io.Reader, reserve func(int) error, extraScratch int) (io.Reader, func() error, error) {
	closeNothing := func() error { return nil }
	switch codec {
	case 0:
		if reserve != nil && extraScratch > 0 {
			if err := reserve(extraScratch); err != nil {
				return nil, nil, err
			}
		}
		return reader, closeNothing, nil
	case 1:
		decoded, err := gzip.NewReader(reader)
		if err != nil {
			return nil, nil, err
		}
		if reserve != nil && extraScratch > 0 {
			if err := reserve(PreviewScratchBytes + extraScratch); err != nil {
				return nil, nil, errors.Join(err, decoded.Close())
			}
		}
		return decoded, decoded.Close, nil
	case 2:
		buffered := bufio.NewReaderSize(reader, 32<<10)
		prefix, peekErr := buffered.Peek(zstd.HeaderMaxSize)
		if peekErr != nil && !errors.Is(peekErr, io.EOF) {
			return nil, nil, peekErr
		}
		var header zstd.Header
		if err := header.Decode(prefix); err != nil {
			return nil, nil, err
		}
		if !header.HasFCS || header.FrameContentSize != uint64(size) {
			return nil, nil, faults.Errorf(diagcatalog.ContentInvalidStoredPayloadFrameLength)
		}
		window := header.WindowSize
		if header.SingleSegment {
			window = header.FrameContentSize
		}
		window = max(uint64(payloadWindowBytes), window)
		if window > MaxBytes {
			return nil, nil, faults.Errorf(diagcatalog.ContentInvalidStoredPayloadFrameLength)
		}
		if reserve != nil {
			if err := reserve(int(3*window) + PreviewScratchBytes + extraScratch); err != nil {
				return nil, nil, err
			}
		}
		decoded, err := zstd.NewReader(buffered, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true), zstd.WithDecoderMaxMemory(window), zstd.WithDecoderMaxWindow(window))
		if err != nil {
			return nil, nil, err
		}
		return decoded, func() error { decoded.Close(); return nil }, nil
	default:
		return nil, nil, faults.Errorf(diagcatalog.ContentUnsupportedPayloadCodec, codec)
	}
}
