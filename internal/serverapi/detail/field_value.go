// Purpose: Locate a JSON value boundary across input pieces without buffering strings or containers.
// Pattern: Small framing cursor over a separately verified JSON source.
// Usage: toolFieldScan uses it for object names and values before projecting a selected field.
// Related: internal/serverapi/detail/field_scan.go.
package detail

import "bytes"

type fieldValueCursor struct {
	started, quoted, escaped, stringRoot, scalar bool
	depth                                        int
}

func (c *fieldValueCursor) consume(body []byte) (int, bool) {
	position := 0
	for position < len(body) {
		if !c.started {
			c.started = true
			switch body[position] {
			case '"':
				c.quoted, c.stringRoot = true, true
			case '{', '[':
				c.depth = 1
			default:
				c.scalar = true
			}
			position++
			continue
		}
		if c.scalar {
			at := bytes.IndexAny(body[position:], ",}] \t\r\n")
			if at < 0 {
				return len(body), false
			}
			return position + at, true
		}
		if c.quoted {
			if c.escaped {
				c.escaped = false
				position++
				continue
			}
			at := bytes.IndexAny(body[position:], "\"\\")
			if at < 0 {
				return len(body), false
			}
			position += at + 1
			if body[position-1] == '\\' {
				c.escaped = true
			} else {
				c.quoted = false
				if c.stringRoot {
					return position, true
				}
			}
			continue
		}
		at := bytes.IndexAny(body[position:], "\"{}[]")
		if at < 0 {
			return len(body), false
		}
		position += at + 1
		switch body[position-1] {
		case '"':
			c.quoted = true
		case '{', '[':
			c.depth++
		case '}', ']':
			c.depth--
			if c.depth == 0 {
				return position, true
			}
		}
	}
	return position, false
}
