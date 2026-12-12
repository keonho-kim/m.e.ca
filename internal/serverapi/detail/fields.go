// Purpose: Select one tool field without copying or decoding unrelated values.
// Pattern: Bounded top-level JSON projection over validated immutable bytes.
// Usage: Detail requests list small field keys or page a selected raw value.
// Related: internal/serverapi/detail/view.go, internal/commands/server/detail.go.
package detail

import (
	"bytes"
	"context"
	"encoding/json"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
)

func selectToolField(ctx context.Context, value any, field string, list bool) (any, error) {
	var raw []byte
	switch v := value.(type) {
	case json.RawMessage:
		raw = v
	case []byte:
		raw = v
	default:
		if list {
			return []string{}, nil
		}
		return nil, fault.New(diag.NotFound, diag.ServerToolDetailWasNotFound)
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '{' || !json.Valid(raw) {
		if list {
			return []string{}, nil
		}
		return nil, fault.New(diag.NotFound, diag.ServerToolDetailWasNotFound)
	}
	scan := toolFieldScan{ctx: ctx, field: field, list: list}
	if err := scan.write(raw); err != nil {
		return nil, err
	}
	keys, err := scan.finish()
	if err != nil {
		return nil, err
	}
	if list {
		return keys, nil
	}
	return json.RawMessage(raw[scan.start:scan.end]), nil
}
