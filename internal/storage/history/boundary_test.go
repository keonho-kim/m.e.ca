// Purpose: Verify complete tool and repair groups at history boundaries.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/storage/history.
// Related: internal/storage/history/boundary.go.
package history

import (
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/tool"
)

func TestTailRetainsAllCallsAndResultsPastByteTarget(t *testing.T) {
	s := TailSelection{Target: 10}
	for i, id := range []string{"b", "a"} {
		if _, ready := s.Keep(int64(5-i), 20, modelapi.Message{Role: "tool", ToolCallID: id}); ready {
			t.Fatal("split call from result")
		}
	}
	boundary, ready := s.Keep(3, 20, modelapi.Message{Role: "assistant", Calls: []tool.Call{{ID: "a"}, {ID: "b"}}})
	if !ready || boundary != 2 {
		t.Fatalf("boundary=%d ready=%v", boundary, ready)
	}
}

func TestTailExcludesOlderOversizedGroupWhenRecentPairFits(t *testing.T) {
	s := TailSelection{Target: 1024}
	messages := []modelapi.Message{
		{Role: "tool", ToolCallID: "recent"},
		{Role: "assistant", Calls: []tool.Call{{ID: "recent"}}},
		{Role: "tool", ToolCallID: "large"},
		{Role: "assistant", Calls: []tool.Call{{ID: "large"}}},
	}
	for i, m := range messages {
		size := 100
		if i == 2 {
			size = 32000
		}
		boundary, ready := s.Keep(int64(4-i), size, m)
		if i < 3 && ready {
			t.Fatal("split a native group")
		}
		if i == 3 && (!ready || boundary != 2) {
			t.Fatalf("older large output retained: boundary=%d ready=%v", boundary, ready)
		}
	}
}

func TestTailKeepsRepairReadAndNativePairs(t *testing.T) {
	s := TailSelection{Target: 1}
	if _, done := s.Keep(4, 100, modelapi.Message{Role: "tool", ToolName: "edit_file", ToolCallID: "edit", Content: `{"Failure":{"code":"text_not_found"}}`}); done {
		t.Fatal("cut before failed call")
	}
	if _, done := s.Keep(3, 100, modelapi.Message{Role: "assistant", Calls: []tool.Call{{ID: "edit", Name: "edit_file", Arguments: []byte(`{"path":"a"}`)}}}); done {
		t.Fatal("repair source was compacted")
	}
	if _, done := s.Keep(2, 100, modelapi.Message{Role: "tool", ToolName: "execute_command", ToolCallID: "read"}); done {
		t.Fatal("cut before read call")
	}
	if boundary, done := s.Keep(1, 100, modelapi.Message{Role: "assistant", Calls: []tool.Call{{ID: "read", Name: "execute_command", Arguments: []byte(`{"command":"cat a"}`)}}}); !done || boundary != 0 {
		t.Fatalf("boundary %d done %v", boundary, done)
	}
}

func TestTailKeepsRepairSourcePastLaterDraft(t *testing.T) {
	s := TailSelection{Target: 150}
	steps := []modelapi.Message{
		{Role: "assistant", Content: "A draft after the failed change"},
		{Role: "tool", ToolName: "edit_file", ToolCallID: "edit", Content: `{"Failure":{"code":"text_not_found"}}`},
		{Role: "assistant", Calls: []tool.Call{{ID: "edit", Name: "edit_file", Arguments: []byte(`{"path":"a"}`)}}},
		{Role: "tool", ToolName: "execute_command", ToolCallID: "read"},
		{Role: "assistant", Calls: []tool.Call{{ID: "read", Name: "execute_command", Arguments: []byte(`{"command":"cat a"}`)}}},
	}
	for i, message := range steps {
		boundary, done := s.Keep(int64(5-i), 100, message)
		if i < 4 && done {
			t.Fatal("discarded the source needed by the latest edit failure")
		}
		if i == 4 && (!done || boundary != 0) {
			t.Fatalf("boundary=%d done=%v", boundary, done)
		}
	}
}
