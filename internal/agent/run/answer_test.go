// Purpose: Verify final answer delivery and retained text.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/agent/run.
// Related: internal/agent/run/run.go, internal/agent/run/finish.go, internal/agent/run/journal.go.
package run

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unsafe"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
)

func TestDirectAnswer(t *testing.T) {
	for _, test := range []struct {
		name, request, answer string
	}{
		{"greeting", "Hello", "Hello"},
		{"JSON example", "Show an example JSON object", `{"tool":"example-only"}`},
		{"long answer", "Explain in detail", strings.Repeat("Detailed answer. ", 2048) + "End."},
		{"empty reply", "Hello", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := &generator{replies: []string{test.answer}}
			expectedCalls := 1
			if test.answer == "" {
				g.replies = append(g.replies, "")
				expectedCalls++
			}
			e := &executor{}
			result, err := fixture(g, e, &journal{}).Run(context.Background(), test.request, emit)
			if len(g.requests) != expectedCalls || e.prepared != 0 || e.executed != 0 || test.answer != "" && result.Text != test.answer {
				t.Fatalf("result=%+v requests=%d prepared=%d executed=%d err=%v", result, len(g.requests), e.prepared, e.executed, err)
			}
			if test.answer == "" {
				if !errors.Is(err, errEmptyReply) || result.Status != runrecord.Stopped {
					t.Fatalf("empty reply result=%+v err=%v", result, err)
				}
			} else if err != nil || result.Status != runrecord.Answered {
				t.Fatalf("answer result=%+v err=%v", result, err)
			}
		})
	}
}

func TestFinalResponseReleasesDiscardedPadding(t *testing.T) {
	raw := strings.Repeat(" ", 1<<20) + "answer\n"
	j := &journal{}
	s := execution{runner: fixture(&generator{}, &executor{}, j), emit: emit}
	if err := s.finish(t.Context(), modelapi.Response{Text: raw}, 0); err != nil {
		t.Fatal(err)
	}
	if s.result.Text != "answer" || len(j.messages) != 1 || j.messages[0].Content != "answer" {
		t.Fatal("final answer changed")
	}
	if unsafe.StringData(s.result.Text) == unsafe.StringData(strings.TrimSpace(raw)) {
		t.Fatal("short answer retains the discarded large backing buffer")
	}
}
