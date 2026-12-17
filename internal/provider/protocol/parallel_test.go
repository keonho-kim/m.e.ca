// Purpose: Verify supported request dialects advertise native multi-call support.
// Pattern: Wire contract tests.
// Usage: go test ./internal/provider/protocol -run TestParallel.
// Related: internal/provider/protocol/request.go, internal/provider/protocol/response_input.go.
package protocol

import (
	"encoding/json"
	"testing"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	toolapi "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/provider/connection"
)

func TestParallelNativeRequests(t *testing.T) {
	for _, kind := range []connection.ProviderKind{connection.OpenRouter, connection.VLLM, connection.LMStudio, connection.Ollama} {
		t.Run(string(kind), func(t *testing.T) {
			_, body, err := Encode(kind, "http://localhost", nil, modelapi.Request{ModelID: "m", MaxOutput: 100, Tools: []toolapi.Definition{{Name: "inspect_fixture", Description: "Read", Parameters: []toolapi.Parameter{{Name: "path", Kind: toolapi.Text, Required: true, MaxBytes: 4096}}}}}, []Message{{Role: "user", Content: "read files"}}, Controls{})
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Parallel *bool `json:"parallel_tool_calls"`
			}
			if err := json.Unmarshal(body, &wire); err != nil {
				t.Fatal(err)
			}
			if kind == connection.Ollama {
				if wire.Parallel != nil {
					t.Fatal("unsupported Ollama field")
				}
			} else if wire.Parallel == nil || !*wire.Parallel {
				t.Fatalf("parallel calls disabled: %s", body)
			}
		})
	}
}

func TestRequiredDelegation(t *testing.T) {
	for _, kind := range []connection.ProviderKind{connection.OpenAI, connection.OpenRouter, connection.Claude, connection.Gemini} {
		request := modelapi.Request{ModelID: "m", MaxOutput: 100, RequireTool: true, Tools: []toolapi.Definition{{Name: "delegate", Description: "Assign work"}}}
		_, body, err := Encode(kind, "http://localhost", nil, request, []Message{{Role: "user", Content: "inspect"}}, Controls{})
		if err != nil {
			t.Fatal(err)
		}
		var wire struct {
			Choice   json.RawMessage `json:"tool_choice"`
			Parallel bool            `json:"parallel_tool_calls"`
			Config   struct {
				Call struct {
					Mode string `json:"mode"`
				} `json:"functionCallingConfig"`
			} `json:"toolConfig"`
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			t.Fatal(err)
		}
		switch kind {
		case connection.Gemini:
			if wire.Config.Call.Mode != "ANY" {
				t.Fatal(string(body))
			}
		case connection.Claude:
			var choice struct{ Type string }
			if json.Unmarshal(wire.Choice, &choice) != nil || choice.Type != "any" {
				t.Fatal(string(body))
			}
		default:
			if string(wire.Choice) != `"required"` || wire.Parallel {
				t.Fatal(string(body))
			}
		}
	}
}
