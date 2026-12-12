// Purpose: Check complete JSON grammar incrementally with a fixed nesting budget.
// Pattern: Explicit syntax state machine.
// Usage: streamedRawJSON validates original bytes without materializing scalar values.
// Related: internal/storage/content/stream_raw.go, internal/storage/content/json_syntax_test.go.
package content

import "bytes"

// A single ASCII set recognizes every JSON string terminator, escape and forbidden control.
const jsonStringStops = "\"\\\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a\x0b\x0c\x0d\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f"

const (
	jsonRootValue byte = iota
	jsonRootDone
	jsonObjectNameOrEnd
	jsonObjectName
	jsonObjectColon
	jsonObjectValue
	jsonObjectEndOrComma
	jsonArrayValueOrEnd
	jsonArrayValue
	jsonArrayEndOrComma
)

// Match encoding/json's maximum depth and legacy handling of duplicate names,
// unpaired surrogate escapes and invalid UTF-8 inside string values.
type rawJSONSyntax struct {
	stack       [10001]byte
	depth       int
	quoted      bool
	name        bool
	escaped     bool
	unicodeLeft byte
	number      byte
	literal     string
}

func (p *rawJSONSyntax) write(piece []byte) bool {
	for len(piece) > 0 {
		if p.quoted && !p.escaped && p.unicodeLeft == 0 {
			plain := bytes.IndexAny(piece, jsonStringStops)
			if plain < 0 {
				return true
			}
			piece = piece[plain:]
			if len(piece) == 0 {
				return true
			}
		}
		value := piece[0]
		if p.number != 0 {
			if p.numberByte(value) {
				piece = piece[1:]
				continue
			}
			if !p.numberComplete() || !p.valueComplete() {
				return false
			}
			p.number = 0 // Reprocess the delimiter in its containing grammar.
			continue
		}
		piece = piece[1:]
		if p.quoted {
			if !p.stringByte(value) {
				return false
			}
			continue
		}
		if p.literal != "" {
			if value != p.literal[0] {
				return false
			}
			p.literal = p.literal[1:]
			if p.literal == "" && !p.valueComplete() {
				return false
			}
			continue
		}
		if jsonSpace(value) {
			continue
		}
		state := &p.stack[p.depth]
		switch *state {
		case jsonObjectNameOrEnd, jsonObjectName:
			if value == '}' && *state == jsonObjectNameOrEnd {
				if !p.closeContainer() {
					return false
				}
			} else if value == '"' {
				p.quoted, p.name = true, true
			} else {
				return false
			}
		case jsonObjectColon:
			if value != ':' {
				return false
			}
			*state = jsonObjectValue
		case jsonObjectEndOrComma:
			if value == ',' {
				*state = jsonObjectName
			} else if value != '}' || !p.closeContainer() {
				return false
			}
		case jsonArrayEndOrComma:
			if value == ',' {
				*state = jsonArrayValue
			} else if value != ']' || !p.closeContainer() {
				return false
			}
		case jsonArrayValueOrEnd:
			if value == ']' {
				if !p.closeContainer() {
					return false
				}
			} else if !p.startValue(value) {
				return false
			}
		case jsonRootValue, jsonObjectValue, jsonArrayValue:
			if !p.startValue(value) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (p *rawJSONSyntax) startValue(value byte) bool {
	switch value {
	case '{', '[':
		if p.depth == len(p.stack)-1 {
			return false
		}
		p.depth++
		p.stack[p.depth] = jsonObjectNameOrEnd
		if value == '[' {
			p.stack[p.depth] = jsonArrayValueOrEnd
		}
	case '"':
		p.quoted, p.name = true, false
	case '-':
		p.number = jsonNumberMinus
	case '0':
		p.number = jsonNumberZero
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		p.number = jsonNumberInteger
	case 't':
		p.literal = "rue"
	case 'f':
		p.literal = "alse"
	case 'n':
		p.literal = "ull"
	default:
		return false
	}
	return true
}

func (p *rawJSONSyntax) stringByte(value byte) bool {
	if p.unicodeLeft > 0 {
		if !(value >= '0' && value <= '9' || value >= 'A' && value <= 'F' || value >= 'a' && value <= 'f') {
			return false
		}
		p.unicodeLeft--
		return true
	}
	if p.escaped {
		p.escaped = false
		switch value {
		case 'u':
			p.unicodeLeft = 4
		case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		default:
			return false
		}
		return true
	}
	switch value {
	case '\\':
		p.escaped = true
	case '"':
		p.quoted = false
		if p.name {
			p.stack[p.depth] = jsonObjectColon
		} else {
			return p.valueComplete()
		}
	default:
		return value >= 0x20
	}
	return true
}

func (p *rawJSONSyntax) valueComplete() bool {
	state := &p.stack[p.depth]
	switch *state {
	case jsonRootValue:
		*state = jsonRootDone
	case jsonObjectValue:
		*state = jsonObjectEndOrComma
	case jsonArrayValue, jsonArrayValueOrEnd:
		*state = jsonArrayEndOrComma
	default:
		return false
	}
	return true
}

func (p *rawJSONSyntax) closeContainer() bool {
	p.depth--
	return p.valueComplete()
}

func (p *rawJSONSyntax) complete() bool {
	if p.number != 0 {
		if !p.numberComplete() || !p.valueComplete() {
			return false
		}
		p.number = 0
	}
	return !p.quoted && p.literal == "" && p.depth == 0 && p.stack[0] == jsonRootDone
}
