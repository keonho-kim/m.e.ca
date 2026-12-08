// Purpose: Require context release to follow a confirmed journal commit across failure and cancellation.
// Pattern: Durable-state boundary regression tests.
// Usage: go test ./internal/agent/run -run TestAgentMemoryReleaseCommitBoundary.
// Related: internal/agent/run/action_result.go, internal/agent/run/context_release.go.
package run

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/memory"
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
)

type releaseBoundaryJournal struct {
	*journal
	beforeCommit func()
	commitError  error
	afterCommit  context.CancelFunc
}

func (j *releaseBoundaryJournal) Commit(ctx context.Context, session string, entries []record.Entry) error {
	j.beforeCommit()
	if j.commitError != nil {
		return j.commitError
	}
	if err := j.journal.Commit(ctx, session, entries); err != nil {
		return err
	}
	if j.afterCommit != nil {
		j.afterCommit()
	}
	return nil
}

func TestAgentMemoryReleaseCommitBoundary(t *testing.T) {
	for _, mode := range []string{"success", "storage failure", "cancel before commit", "cancel after commit"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			original := strings.Repeat("saved original result ", 300)
			call := tool.Call{ID: "original-code", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 1"}`)}
			j := &journal{messages: []model.Message{
				{Role: "assistant", Calls: []tool.Call{call}},
				{ID: "result-1", Role: "tool", ToolName: "codemode", ToolCallID: call.ID, Content: original},
			}}
			r := fixture(&generator{}, &executor{}, j)
			r.MemoryReader = memoryReaderFixture{}
			boundary := &releaseBoundaryJournal{journal: j}
			r.Journal = boundary
			s, closeRun, err := r.start(ctx, "release completed result", emit, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(closeRun)
			if err := s.restoreHistory(ctx); err != nil {
				t.Fatal(err)
			}
			boundary.beforeCommit = func() {
				if s.messages[1].Content != original {
					t.Error("working context changed before its release committed")
				}
			}
			failure := errors.New("release journal unavailable")
			if mode == "storage failure" {
				boundary.commitError = failure
			}
			if mode == "cancel after commit" {
				boundary.afterCommit = cancel
			}
			release := tool.Call{ID: "release", Name: memory.ReleaseTool, Arguments: json.RawMessage(`{"message_ids":["result-1"]}`)}
			validated, err := s.validateCall(release)
			if err != nil {
				t.Fatal(err)
			}
			op, err := s.prepareContextTool(release)
			if err != nil {
				t.Fatal(err)
			}
			outcome, err := op.Execute(ctx, true)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "cancel before commit" {
				cancel()
			}
			event := record.Event{Kind: "tool_succeeded", CallID: release.ID, Call: &release, Operation: &tool.Operation{Name: release.Name}}
			err = s.acceptResult(ctx, validated, outcome, nil, event)
			switch mode {
			case "storage failure":
				if !errors.Is(err, failure) || !errors.Is(err, errRuntimeRecord) {
					t.Fatalf("storage failure was lost: %v", err)
				}
			case "cancel before commit":
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cancellation was lost: %v", err)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
			}
			committed := mode == "success" || mode == "cancel after commit"
			if strings.Contains(s.messages[1].Content, memory.ReleasedResult) != committed || (len(j.events) > 0) != committed {
				t.Fatal("working release and durable outcome disagree")
			}
			if j.messages[1].Content != original || len(s.messages[0].Calls) != 1 || s.messages[1].ToolCallID != call.ID {
				t.Fatal("release changed the original or native call/result relationship")
			}
		})
	}
}
