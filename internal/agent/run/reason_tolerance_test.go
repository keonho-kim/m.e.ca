// Purpose: Verify private reason tolerance preserves model guidance and effect boundaries.
// Pattern: Scripted runtime-to-filesystem contract tests.
// Usage: go test ./internal/agent/run -run TestReasonTolerance.
// Related: internal/tools/local/catalog/arguments.go, internal/tools/local/catalog/reason.go.
package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestReasonTolerancePreservesAcceptedTextAndModelLimit(t *testing.T) {
	r, _, root, _, _ := realBatchRunner(t, nil)
	reason := strings.Repeat("한", 128)
	g := &generator{replies: []string{nativeCall("write_file", map[string]any{
		"reason": reason, "path": "note.txt", "content": "ready",
	}), "Done"}}
	r.Generator = g
	succeeded := 0
	result, err := r.Run(t.Context(), "Create note.txt.", func(event runrecord.Event) error {
		if event.Kind == "tool_succeeded" && event.Call != nil && event.Call.Name == "write_file" {
			succeeded++
			var input struct{ Reason string }
			if err := json.Unmarshal(event.Call.Arguments, &input); err != nil || input.Reason != reason {
				t.Fatal("accepted reason was truncated or lost")
			}
		}
		return nil
	})
	if err != nil || result.Status != runrecord.Answered || succeeded != 1 {
		t.Fatalf("result=%+v succeeded=%d error=%v", result, succeeded, err)
	}
	if body, err := os.ReadFile(filepath.Join(root, "note.txt")); err != nil || string(body) != "ready" {
		t.Fatalf("file=%q error=%v", body, err)
	}
	for _, request := range g.requests {
		if !strings.Contains(request.Tools[0].Description, "max 64 Unicode code points") {
			t.Fatal("model guidance lost its 64-character limit")
		}
	}
}

func TestReasonToleranceRejectsLongTextWithAdvertisedLimit(t *testing.T) {
	r, _, root, _, _ := realBatchRunner(t, nil)
	invalid := nativeCall("write_file", map[string]any{
		"reason": strings.Repeat("x", 129), "path": "unexpected", "content": "rejected",
	})
	g := &generator{replies: []string{invalid, "The operation did not run."}}
	r.Generator = g
	result, err := r.Run(t.Context(), "Inspect the request boundary.", emit)
	if err != nil || result.Status != runrecord.Answered || len(g.requests) != 2 {
		t.Fatalf("result=%+v requests=%d error=%v", result, len(g.requests), err)
	}
	if _, err := os.Stat(filepath.Join(root, "unexpected")); !os.IsNotExist(err) {
		t.Fatalf("rejected operation changed files: %v", err)
	}
	feedback := g.requests[1].Messages[len(g.requests[1].Messages)-1].Content
	if !strings.Contains(feedback, "up to 64 characters") || strings.Contains(feedback, "128") {
		t.Fatalf("model received the private tolerance: %s", feedback)
	}
}
