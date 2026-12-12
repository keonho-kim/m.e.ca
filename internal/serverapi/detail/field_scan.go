// Purpose: Select bounded top-level field metadata or stream one value from a verified JSON object.
// Pattern: Incremental field projection with bounded names and no retained scalar values.
// Usage: Materialized and streamed tool views share selection, duplicate and field-list contracts.
// Related: internal/serverapi/detail/fields.go, internal/serverapi/detail/field_value.go, internal/serverapi/detail/cache.go.
package detail

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type toolFieldScan struct {
	ctx                              context.Context
	field                            string
	list                             bool
	emit                             func([]byte) error
	phase                            byte
	position, start, end             int64
	name                             string
	key                              []byte
	keyLong                          bool
	cursor                           fieldValueCursor
	names                            []string
	seen                             map[string]bool
	nameBytes, matches               int
	invalidList, notObject, selected bool
}

func (s *toolFieldScan) write(body []byte) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	advance := func(n int) { body = body[n:]; s.position += int64(n) }
	for len(body) > 0 {
		if s.notObject {
			advance(len(body))
			continue
		}
		if s.phase != 2 && s.phase != 4 {
			space := len(body) - len(bytes.TrimLeft(body, " \t\r\n"))
			advance(space)
			if len(body) == 0 {
				break
			}
		}
		switch s.phase {
		case 0:
			if body[0] != '{' {
				s.notObject = true
				continue
			}
			advance(1)
			s.phase = 1
		case 1:
			if body[0] == '}' {
				advance(1)
				s.phase = 6
				continue
			}
			if body[0] != '"' {
				return fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
			}
			s.key = s.key[:0]
			s.keyLong = false
			s.cursor = fieldValueCursor{}
			s.phase = 2
		case 2:
			n, done := s.cursor.consume(body)
			if !s.keyLong {
				if len(s.key)+n > 2048 {
					s.keyLong = true
					s.key = s.key[:0]
				} else {
					s.key = append(s.key, body[:n]...)
				}
			}
			advance(n)
			if done {
				s.name = ""
				if !s.keyLong {
					if err := json.Unmarshal(s.key, &s.name); err != nil {
						return err
					}
				}
				if s.list && !s.invalidList {
					if s.seen == nil {
						s.seen = make(map[string]bool)
					}
					s.nameBytes += len(s.name)
					if s.name == "" || len(s.name) > 512 || s.seen[s.name] || len(s.names) >= 64 || s.nameBytes > 4096 {
						s.invalidList = true
						s.names = nil
						s.seen = nil
					} else {
						s.seen[s.name] = true
						s.names = append(s.names, s.name)
					}
				}
				s.phase = 3
			}
		case 3:
			if body[0] != ':' {
				return fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
			}
			advance(1)
			s.phase = 7
		case 7:
			s.selected = !s.list && s.name == s.field
			if s.selected {
				s.matches++
				if s.matches > 1 {
					return fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
				}
				s.start = s.position
			}
			s.cursor = fieldValueCursor{}
			s.phase = 4
		case 4:
			n, done := s.cursor.consume(body)
			if s.selected && s.emit != nil && n > 0 {
				if err := s.emit(body[:n]); err != nil {
					return err
				}
			}
			advance(n)
			if done {
				if s.selected {
					s.end = s.position
				}
				s.phase = 5
			}
		case 5:
			switch body[0] {
			case ',':
				s.phase = 1
			case '}':
				s.phase = 6
			default:
				return fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
			}
			advance(1)
		case 6:
			return fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
		}
	}
	return nil
}

func (s *toolFieldScan) finish() ([]string, error) {
	if s.list {
		if s.notObject || s.invalidList {
			return []string{}, nil
		}
		if s.phase != 6 {
			return nil, fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
		}
		slices.Sort(s.names)
		if s.names == nil {
			s.names = []string{}
		}
		return s.names, nil
	}
	if s.notObject || s.matches == 0 {
		return nil, fault.New(diag.NotFound, diag.ServerToolDetailWasNotFound)
	}
	if s.phase != 6 {
		return nil, fault.New(diag.InvalidArgument, diag.ServerPageInvalid)
	}
	return nil, nil
}
