// Purpose: Verify a durable context release skips large payload restoration on resumption.
// Pattern: Repository contract test.
// Usage: go test ./internal/storage/sqlite -run TestContextRelease.
// Related: internal/storage/sqlite/context_release.go, internal/storage/sqlite/context.go.
package sqlite

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/memory"
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
)

func TestContextReleaseSkipsOriginalPayloadBeforeHydration(t *testing.T) {
	s, err := newTestStore(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	id := s.Session().ID
	call := tool.Call{ID: "code-call", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 1"}`)}
	if err := s.Commit(t.Context(), id, []record.Entry{
		{Message: &model.Message{Role: "assistant", Calls: []tool.Call{call}}},
		{Message: &model.Message{ID: "code-result", Role: "tool", ToolCallID: call.ID, ToolName: call.Name, Content: strings.Repeat("large log line\n", 20<<10)}},
	}); err != nil {
		t.Fatal(err)
	}
	args := json.RawMessage(`{"message_ids":["code-result"]}`)
	release := record.Event{Kind: "tool_succeeded", Text: "release_context completed", CallID: "release-call", Call: &tool.Call{ID: "release-call", Name: memory.ReleaseTool, Arguments: args}, Operation: &tool.Operation{Name: memory.ReleaseTool, Status: "tool_succeeded", CallID: "release-call"}, Output: json.RawMessage(`{"released":["code-result"]}`)}
	if err := s.RecordEvent(t.Context(), id, release); err != nil {
		t.Fatal(err)
	}
	ids, err := s.ContextReleaseIDs(t.Context(), id, 0)
	if err != nil || len(ids) != 1 || ids[0] != "code-result" {
		t.Fatalf("saved release: %v %v", ids, err)
	}
	// A corrupted payload proves the released body is not restored, while the
	// retained assistant/tool pair still reaches the model projection.
	if _, err := s.db.ExecContext(t.Context(), "UPDATE payloads SET body=x'00'"); err != nil {
		t.Fatal(err)
	}
	messages, err := s.ContextMessagesSelected(t.Context(), id, 0, 1<<20, true, nil, ids)
	if err != nil || len(messages) != 2 || messages[1].Content != memory.ReleasedResult+" Source ID: code-result" {
		t.Fatalf("restored working context: %d %v", len(messages), err)
	}
}
