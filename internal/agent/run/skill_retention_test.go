// Purpose: Verify explicit skill loading and retention across compaction.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/agent/run.
// Related: internal/agent/run/action_result.go, internal/agent/run/runner.go, internal/agent/run/skills.go.
package run

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/skills/instruction"
)

func TestSkillRetentionAfterCompaction(t *testing.T) {
	for _, tc := range []struct {
		name      string
		revisions []int
	}{
		{"repeated", []int{1, 1, 1, 1}},
		{"superseded", []int{1, 2, 3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fixture(&generator{}, &executor{}, &journal{})
			s, release, err := r.start(t.Context(), "Review", emit, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			metadata := instruction.Metadata{ID: "project:review", Name: "review", Source: "project", Description: "Review"}
			for i, revision := range tc.revisions {
				doc := instruction.Document{
					Metadata: metadata,
					Revision: fmt.Sprintf("%064x", revision),
					Body:     fmt.Sprintf("instruction-version-%d", revision),
				}
				encoded, err := json.Marshal(doc)
				if err != nil {
					t.Fatal(err)
				}
				call := validatedCall{call: toolapi.Call{ID: fmt.Sprintf("call_%d", i), Name: "load_skill"}}
				if err := s.acceptResult(t.Context(), call, toolapi.Result{Content: encoded, Skill: &doc}, nil); err != nil {
					t.Fatal(err)
				}
			}
			s.context.messages = nil
			s.context.memoryContext = "Older history was compacted"
			request, err := s.request(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			var content strings.Builder
			for _, m := range request.Messages {
				content.WriteString(m.Content)
			}
			text := content.String()
			want := fmt.Sprintf("instruction-version-%d", tc.revisions[len(tc.revisions)-1])
			if strings.Count(text, "instruction-version-") != 1 || !strings.Contains(text, want) {
				t.Fatalf("expected one copy of %q after compaction", want)
			}
		})
	}
}

type instructionLoader struct {
	calls    int
	selected instruction.Selector
	explicit bool
}

func (l *instructionLoader) Load(_ context.Context, selected instruction.Selector, explicit bool) (instruction.Document, error) {
	l.calls++
	l.selected, l.explicit = selected, explicit
	return instruction.Document{Metadata: instruction.Metadata{ID: "project:review", Name: "review", Source: "project"}, Revision: strings.Repeat("a", 64), Body: "instruction-loader-contract-canary"}, nil
}

func TestSkillLoaderContract(t *testing.T) {
	g := &generator{replies: []string{"Done"}}
	r := fixture(g, &executor{}, &journal{})
	loader := &instructionLoader{}
	r.Skills = loader
	if _, err := r.Run(t.Context(), "Use #review", emit); err != nil {
		t.Fatal(err)
	}
	if loader.calls != 1 || loader.selected.ID != "review" || !loader.explicit {
		t.Fatal("explicit read intent did not reach the loader", loader)
	}
	copies := 0
	for _, m := range g.requests[0].Messages {
		copies += strings.Count(m.Content, "instruction-loader-contract-canary")
	}
	if copies != 1 {
		t.Fatal("loaded instructions missing or duplicated", copies)
	}
}
