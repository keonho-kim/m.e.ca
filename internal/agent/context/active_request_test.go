// Purpose: Verify request and tool boundaries in a reduced model context.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/agent/context.
// Related: internal/agent/context/request.go.
package context

import (
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
)

func TestActiveRequestAppearsOnceAfterCompaction(t *testing.T) {
	objective := "Create only the requested directories and empty files."
	for _, history := range [][]modelapi.Message{
		nil,
		{{Role: "user", Content: objective}, {Role: "assistant", Content: "created empty files"}},
	} {
		request, err := Build(Input{System: "rules", Objective: objective, Memory: "Old task: implement an unrelated feature.", Messages: history, Redact: func(s string) string { return s }, MaxBytes: 20000})
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, m := range request.Messages {
			if m.Role == "user" && m.Content == objective {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("active request count=%d: %+v", count, request.Messages)
		}

	}
}

func TestMinimalContextKeepsOneRequestAndEndsWithToolResult(t *testing.T) {
	request, err := Build(Input{Objective: "Implement this", Messages: []modelapi.Message{
		{Role: "user", Content: "Implement this"},
		{Role: "assistant", Content: "Working"},
	}, Redact: func(s string) string { return s }, MaxBytes: 10000})
	if err != nil || len(request.Messages) != 3 || request.Messages[2].Content != "Working" {
		t.Fatalf("request=%+v err=%v", request, err)
	}
}
