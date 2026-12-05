// Purpose: Keep model-only representations scoped to paired results and current redaction revisions.
// Pattern: Context projection contract tests.
// Usage: go test ./internal/agent/context -run TestToolRepresentation.
// Related: internal/agent/context/projection.go, internal/agent/context/representation/encode.go.
package context

import (
	"strings"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
)

func TestToolRepresentationScopeReuseAndRedaction(t *testing.T) {
	var p Projection
	version, transformed := 0, 0
	in := Input{MaxBytes: 1 << 20, Projection: &p, RedactionVersion: func() int { return version }, Redact: func(s string) string { return strings.ReplaceAll(s, "secret", "masked") }}
	in.RepresentToolResult = func(s string) string {
		transformed++
		if strings.Contains(s, "secret") {
			t.Fatal("representation saw unmasked credentials")
		}
		return "represented:" + s
	}
	in.Messages = []modelapi.Message{
		{Role: "user", Content: "secret"},
		{Role: "assistant", Calls: []toolapi.Call{{ID: "one", Name: "codemode", Arguments: []byte(`{"code":"return 1"}`)}}},
		{Role: "tool", ToolCallID: "one", ToolName: "codemode", Content: "secret"},
	}
	for range 3 {
		request, err := Build(in)
		if err != nil || request.Messages[3].Content != "represented:masked" || request.Messages[1].Content != "masked" {
			t.Fatal(request, err)
		}
	}
	if transformed != 1 || in.Messages[2].Content != "secret" {
		t.Fatal("unchanged history transformed again or canonical result changed")
	}
	version++
	Build(in)
	if transformed != 2 {
		t.Fatal("redaction revision reused stale representation")
	}
	in.Messages[2].TransientObservation = true
	request, err := Build(in)
	if err != nil || request.Messages[3].Content != "masked" || transformed != 2 {
		t.Fatal("transient cursor observation transformed", err)
	}
	in.Messages = in.Messages[2:]
	request, err = Build(in)
	if err != nil || strings.Contains(request.Messages[1].Content, "represented:") || transformed != 2 {
		t.Fatal("orphan result was represented", err)
	}
	in.Messages = nil
	Build(in)
	if len(p.entries) != 0 {
		t.Fatal("retired projections retained")
	}
}
