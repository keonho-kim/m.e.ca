// Purpose: Define an explicit public detail JSON schema that excludes private runtime and provider state.
// Pattern: Allowlisted wire document projection.
// Usage: The detail cache marshals these owned DTOs and masks JSON values before paging.
// Related: internal/serverapi/detail/event.go, docs/server.md.
package detail

import (
	"github.com/keonho-kim/meca/internal/commands/server"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

type document struct {
	Kind     string   `json:"kind"`
	Sequence int64    `json:"sequence,string,omitempty"`
	Message  *message `json:"message,omitempty"`
	Event    *event   `json:"event,omitempty"`
}

type message struct {
	ID         string `json:"id,omitempty"`
	Role       string `json:"role"`
	Content    string `json:"content"`
	Incomplete bool   `json:"incomplete,omitempty"`
}

func documentValue(original server.DetailOriginal) (document, error) {
	var value document
	switch {
	case original.Tool != nil:
		value.Kind, value.Event = "tool", publicEvent(*original.Tool)
	case original.History != nil:
		h := original.History
		value.Kind, value.Sequence = h.Kind, h.Sequence
		if h.Kind == "message" {
			m := h.Message
			value.Message = &message{m.ID, m.Role, m.Content, m.Incomplete}
		} else {
			value.Event = publicEvent(h.Event)
		}
	default:
		return document{}, faults.Errorf(diagcatalog.DetailDetailHasNoVisibleOriginal)
	}
	return value, nil
}
