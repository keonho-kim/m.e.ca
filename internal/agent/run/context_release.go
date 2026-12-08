// Purpose: Replace released code-result bodies only after their release action is saved.
// Pattern: Durable working-context projection.
// Usage: Result acceptance and session restoration apply the same source IDs.
// Related: internal/agent/run/context_tools.go, internal/storage/sqlite/context_release.go.
package run

import (
	"encoding/json"

	"github.com/keonho-kim/meca/internal/agent/memory"
	modelapi "github.com/keonho-kim/meca/internal/agent/model"
)

func (s *execution) applyContextRelease(raw json.RawMessage) error {
	var input struct {
		MessageIDs []string `json:"message_ids"`
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return err
	}
	for i, message := range s.messages {
		for _, id := range input.MessageIDs {
			if message.ID == id {
				s.projection.ForgetMessage(i)
			}
		}
	}
	applyReleased(s.messages, input.MessageIDs)
	return s.reserveContext(contextMessageBytes(s.messages))
}

func applyReleased(messages []modelapi.Message, ids []string) {
	if len(ids) == 0 {
		return
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	for i := range messages {
		if selected[messages[i].ID] && messages[i].Role == "tool" && messages[i].ToolName == "codemode" {
			messages[i].Content = memory.ReleasedResult + " Source ID: " + messages[i].ID
			messages[i].Images = nil
		}
	}
}
