// Purpose: Select bounded original-text ranges and surrounding masking context in one verified pass.
// Pattern: Streaming read projection.
// Usage: Large saved-memory search and read retain only the selected text and credential lookaround.
// Related: internal/storage/sqlite/memory_stream_source.go, internal/redaction/range.go.
package sqlite

import (
	"bytes"
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/keonho-kim/meca/internal/processmemory"
)

const memoryMaskSurrounding = 4096 // More than the maximum normalized credential length.

type memoryTextWindow struct {
	text          string
	before, after []byte
	length        int
}

func (m *largeMemorySource) textRanges(ctx context.Context, starts []int, limit int, withMask bool, lease *processmemory.PayloadLease) ([]memoryTextWindow, error) {
	// Include capacity slack, masking copies and the one shared normalized tail.
	windowBytes := 2 * (limit + utf8.UTFMax)
	if withMask {
		windowBytes += 4 * memoryMaskSurrounding
	}
	if err := lease.Resize((len(starts) + 4) * windowBytes); err != nil {
		return nil, err
	}
	windows := make([]memoryTextWindow, len(starts))
	selected := make([]strings.Builder, len(starts))
	ends := make([]int, len(starts))
	for i, start := range starts {
		selected[i].Grow(limit + utf8.UTFMax)
		ends[i] = start + limit + utf8.UTFMax
	}
	position := 0
	var before []byte
	length, err := m.stream(ctx, func(piece []byte) error {
		pieceStart, pieceEnd := position, position+len(piece)
		position = pieceEnd
		for i, start := range starts {
			window := &windows[i]
			if withMask && start >= pieceStart && start < pieceEnd {
				window.before = appendMemoryMaskTail(bytes.Clone(before), piece[:start-pieceStart])
			}
			if ends[i] >= pieceStart && ends[i] < pieceEnd {
				for ends[i] > pieceStart && !utf8.RuneStart(piece[ends[i]-pieceStart]) {
					ends[i]--
				}
			}
			from, through := max(start, pieceStart), min(ends[i], pieceEnd)
			if from < through {
				_, _ = selected[i].Write(piece[from-pieceStart : through-pieceStart])
			}
			if withMask && pieceEnd > ends[i] && len(window.after) < memoryMaskSurrounding {
				window.after = appendMemoryMaskHead(window.after, piece[max(0, ends[i]-pieceStart):])
			}
		}
		if withMask {
			before = appendMemoryMaskTail(before, piece)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i, start := range starts {
		window := &windows[i]
		window.length = length
		window.text = selected[i].String()
		if maximum := max(0, length-start); len(window.text) > maximum {
			window.text = window.text[:maximum]
		}
	}
	return windows, nil
}

func (w memoryTextWindow) mask(ctx context.Context, start, end int, redactRange func(string, int, int) (string, error)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	before := string(w.before) + sanitizeMemoryText([]byte(w.text[:start]))
	selected := sanitizeMemoryText([]byte(w.text[start:end]))
	after := sanitizeMemoryText([]byte(w.text[end:])) + string(w.after)
	text := before + selected + after
	return redactRange(text, len(before), len(before)+len(selected))
}

func appendMemoryMaskTail(previous, piece []byte) []byte {
	if len(piece) >= memoryMaskSurrounding {
		cut := len(piece) - memoryMaskSurrounding
		for cut < len(piece) && !utf8.RuneStart(piece[cut]) {
			cut++
		}
		if bytes.IndexFunc(piece[cut:], removedMemoryControl) < 0 {
			return append(previous[:0], piece[cut:]...)
		}
	}
	clean := piece
	if bytes.IndexFunc(piece, removedMemoryControl) >= 0 {
		clean = []byte(sanitizeMemoryText(piece))
	}
	if len(clean) >= memoryMaskSurrounding {
		cut := len(clean) - memoryMaskSurrounding
		for cut < len(clean) && !utf8.RuneStart(clean[cut]) {
			cut++
		}
		return append(previous[:0], clean[cut:]...)
	}
	previous = append(previous, clean...)
	if len(previous) > memoryMaskSurrounding {
		cut := len(previous) - memoryMaskSurrounding
		for cut < len(previous) && !utf8.RuneStart(previous[cut]) {
			cut++
		}
		copy(previous, previous[cut:])
		previous = previous[:len(previous)-cut]
	}
	return previous
}

func appendMemoryMaskHead(previous, piece []byte) []byte {
	for len(piece) > 0 && len(previous) < memoryMaskSurrounding {
		value, size := utf8.DecodeRune(piece)
		piece = piece[size:]
		if removedMemoryControl(value) {
			continue
		}
		if len(previous)+size > memoryMaskSurrounding {
			break
		}
		previous = utf8.AppendRune(previous, value)
	}
	return previous
}

func removedMemoryControl(value rune) bool {
	return unicode.IsControl(value) && value != '\n' && value != '\t'
}

func sanitizeMemoryText(text []byte) string {
	if bytes.IndexFunc(text, removedMemoryControl) < 0 {
		return string(text)
	}
	return strings.Map(func(value rune) rune {
		if removedMemoryControl(value) {
			return -1
		}
		return value
	}, string(text))
}
