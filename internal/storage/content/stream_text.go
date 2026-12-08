// Purpose: Verify a stored text payload while delivering decoded pieces with bounded scratch.
// Pattern: Streaming content codec.
// Usage: SQLite memory reads keep callbacks provisional until StreamText returns successfully.
// Related: internal/storage/content/prefix_stream.go, internal/storage/sqlite/text_prefix.go.
package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

const streamTextScratch = 128 << 10

type textStreamParser interface {
	write([]byte, func([]byte) error) error
	finish(func([]byte) error) error
}

// StreamText emits provisional pieces. Callers must discard them if verification fails.
// The raw form is JSON text stored without its surrounding message string quotes.
func StreamText(ctx context.Context, codec, size int, id string, source io.Reader, raw bool, reserve func(int) error, emit func([]byte) error) (err error) {
	if size < 1 || size > MaxBytes || emit == nil {
		return fault.Errorf(diag.ContentInvalidStoredTextLengthOrPreviewLimit)
	}
	decoded, closeDecoded, err := openTextStream(codec, size, source, reserve, streamTextScratch)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeDecoded()) }()
	input := io.LimitReader(decoded, int64(size)+1)
	digest := sha256.New()
	buffer := make([]byte, 32<<10)
	var parser textStreamParser
	if raw {
		parser = &streamedRawJSON{}
	} else {
		parser = &streamedJSONString{segment: make([]byte, 0, 32<<10)}
	}
	total, emptyReads := 0, 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, readErr := input.Read(buffer)
		if n == 0 && readErr == nil {
			emptyReads++
			if emptyReads >= 100 {
				return io.ErrNoProgress
			}
		} else {
			emptyReads = 0
		}
		if n > 0 {
			total += n
			if total > size {
				return fault.Errorf(diag.ContentStoredPayloadLengthExceeded)
			}
			if _, err := digest.Write(buffer[:n]); err != nil {
				return err
			}
			err = parser.write(buffer[:n], emit)
			if err != nil {
				return err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if total != size || hex.EncodeToString(digest.Sum(nil)) != id {
		return fault.Errorf(diag.ContentStoredPayloadIntegrityCheckFailed)
	}
	return parser.finish(emit)
}

type streamedJSONString struct {
	segment     []byte
	state       byte
	digits      byte
	codeUnit    uint16
	pendingHigh bool
}

func (p *streamedJSONString) write(body []byte, emit func([]byte) error) error {
	for len(body) > 0 {
		if p.state == 1 {
			plain := bytes.IndexAny(body, `"\`)
			if plain < 0 {
				plain = len(body)
			}
			if plain > 0 {
				if bytes.IndexFunc(body[:plain], func(value rune) bool { return value < 0x20 }) >= 0 {
					return fault.Errorf(diag.ContentInvalidStoredTextControlCharacter)
				}
				for plain > 0 {
					take := min(plain, (32<<10)+utf8.UTFMax-len(p.segment))
					if take == 0 {
						return fault.Errorf(diag.ContentInvalidStoredTextPrefix)
					}
					p.segment = append(p.segment, body[:take]...)
					body, plain = body[take:], plain-take
					p.pendingHigh = false
					if len(p.segment) >= 32<<10 && completeTextRune(p.segment) {
						if err := p.flush(emit); err != nil {
							return err
						}
					}
				}
				continue
			}
		}
		value := body[0]
		body = body[1:]
		switch p.state {
		case 0:
			if jsonSpace(value) {
				continue
			}
			if value != '"' {
				return fault.Errorf(diag.ContentStoredTextMustBeAJSONString)
			}
			p.state = 1
		case 1:
			if value == '"' {
				if err := p.flush(emit); err != nil {
					return err
				}
				p.state = 4
				continue
			}
			if value < 0x20 {
				return fault.Errorf(diag.ContentInvalidStoredTextControlCharacter)
			}
			p.segment = append(p.segment, value)
			if value == '\\' {
				p.state = 2
			} else {
				p.pendingHigh = false
			}
		case 2:
			p.segment = append(p.segment, value)
			switch value {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				p.state, p.pendingHigh = 1, false
			case 'u':
				p.state, p.digits, p.codeUnit = 3, 4, 0
			default:
				return fault.Errorf(diag.ContentInvalidStoredTextEscape)
			}
		case 3:
			p.segment = append(p.segment, value)
			var digit uint16
			switch {
			case value >= '0' && value <= '9':
				digit = uint16(value - '0')
			case value >= 'a' && value <= 'f':
				digit = uint16(value-'a') + 10
			case value >= 'A' && value <= 'F':
				digit = uint16(value-'A') + 10
			default:
				return fault.Errorf(diag.ContentInvalidStoredTextUnicodeEscape)
			}
			p.codeUnit = p.codeUnit<<4 | digit
			p.digits--
			if p.digits == 0 {
				p.state = 1
				p.pendingHigh = p.codeUnit >= 0xD800 && p.codeUnit <= 0xDBFF
			}
		case 4:
			if !jsonSpace(value) {
				return fault.Errorf(diag.ContentInvalidStoredTextSuffix)
			}
		}
		if len(p.segment) >= 32<<10 && p.state == 1 {
			if p.pendingHigh && len(p.segment) >= (32<<10)+6 {
				if err := p.flushPrefix(len(p.segment)-6, emit); err != nil {
					return err
				}
			} else if !p.pendingHigh && completeTextRune(p.segment) {
				if err := p.flush(emit); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (p *streamedJSONString) finish(emit func([]byte) error) error {
	if p.state != 4 {
		return fault.Errorf(diag.ContentIncompleteStoredText)
	}
	return p.flush(emit)
}

func (p *streamedJSONString) flush(emit func([]byte) error) error {
	return p.flushPrefix(len(p.segment), emit)
}

func (p *streamedJSONString) flushPrefix(count int, emit func([]byte) error) error {
	if count == 0 {
		return nil
	}
	var value []byte
	if bytes.IndexByte(p.segment[:count], '\\') < 0 && utf8.Valid(p.segment[:count]) {
		value = p.segment[:count]
	} else {
		quoted := make([]byte, 0, count+2)
		quoted = append(quoted, '"')
		quoted = append(quoted, p.segment[:count]...)
		quoted = append(quoted, '"')
		var decoded string
		if err := json.Unmarshal(quoted, &decoded); err != nil {
			return err
		}
		value = []byte(decoded)
	}
	if err := emit(value); err != nil {
		return err
	}
	p.segment = append(p.segment[:0], p.segment[count:]...)
	return nil
}

func completeTextRune(body []byte) bool {
	at := len(body) - 1
	for at > 0 && !utf8.RuneStart(body[at]) {
		at--
	}
	return utf8.FullRune(body[at:])
}
