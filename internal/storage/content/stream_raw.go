// Purpose: Validate raw JSON without retaining complete strings, numbers or containers.
// Pattern: Bounded incremental content parser.
// Usage: StreamText shares length/digest verification and emits only provisional UTF-8-aligned pieces.
// Related: internal/storage/content/stream_text.go, internal/storage/content/json_syntax.go.
package content

import (
	"unicode/utf8"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type streamedRawJSON struct {
	syntax rawJSONSyntax
	chunks rawTextChunks
}

func (p *streamedRawJSON) write(piece []byte, emit func([]byte) error) error {
	if !p.syntax.write(piece) {
		return fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
	}
	return p.chunks.write(piece, emit)
}

func (p *streamedRawJSON) finish(emit func([]byte) error) error {
	if !p.syntax.complete() {
		return fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
	}
	return p.chunks.finish(emit)
}

type rawTextChunks struct {
	buffer  [32<<10 + utf8.UTFMax]byte
	pending int
}

func (r *rawTextChunks) write(piece []byte, emit func([]byte) error) error {
	copy(r.buffer[r.pending:], piece)
	size := r.pending + len(piece)
	end := size
	for start := max(0, end-utf8.UTFMax); start < end; start++ {
		if utf8.RuneStart(r.buffer[start]) && !utf8.FullRune(r.buffer[start:end]) {
			end = start
			break
		}
	}
	if end > 0 {
		if err := emit(r.buffer[:end]); err != nil {
			return err
		}
	}
	r.pending = copy(r.buffer[:], r.buffer[end:size])
	return nil
}

func (r *rawTextChunks) finish(emit func([]byte) error) error {
	if r.pending == 0 {
		return nil
	}
	if !utf8.Valid(r.buffer[:r.pending]) {
		return fault.Errorf(diag.ContentInvalidStoredTextPrefix)
	}
	return emit(r.buffer[:r.pending])
}
