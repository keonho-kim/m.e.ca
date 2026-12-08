// Purpose: Project saved conversation memory without summarizing original tool-result text.
// Pattern: Pure history projection.
// Usage: SQLite memory search and source reads share stable roles and original byte coordinates.
// Related: internal/storage/history/compaction.go, internal/storage/sqlite/memory_sources.go.
package history

import (
	"strings"

	"github.com/keonho-kim/meca/internal/agent/compact"
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/team/channel"
)

func Experience(page []Record) ([]compact.Record, error) {
	var records []compact.Record
	for _, record := range page {
		if record.Kind != "message" {
			projected, err := Compaction([]Record{record})
			if err != nil {
				return nil, err
			}
			records = append(records, projected...)
			continue
		}
		role, text := memoryMessage(record.Message)
		if strings.TrimSpace(text) != "" {
			records = append(records, compact.Record{Sequence: record.Sequence, Role: role, Text: text})
		}
	}
	return records, nil
}

func memoryMessage(message model.Message) (string, string) {
	if channel.IsPeer(message) {
		return "peer", message.Content
	}
	switch message.Role {
	case "user", "assistant":
		if message.Incomplete {
			return "unfinished_assistant_draft", message.Content
		}
		return message.Role, message.Content
	case "tool":
		if !message.TransientObservation {
			return "observation", message.Content
		}
	}
	return "", ""
}
