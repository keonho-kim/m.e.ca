// Purpose: Verify native continuation, integers and tool originals survive the host wire format.
// Pattern: Lossless boundary round-trip tests.
// Usage: go test ./internal/host.
// Related: internal/host/codec.go, internal/agent/model/native_identity.go.
package host_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/host"
	"github.com/keonho-kim/meca/internal/host/hosttest"
)

func TestNativeBytesRoundTrip(t *testing.T) {
	arguments := []byte(`{"value":9007199254740993,"tiny":1e-999,"unicode":"한글"}`)
	original := model.Request{ModelID: "model", Messages: []model.Message{{Role: "assistant", ReasoningState: []byte(`{"opaque":9007199254740993}`), Calls: []tool.Call{{ID: "provider", ExecutionID: "execution", Name: "codemode", Arguments: arguments}}}}}
	body, err := json.Marshal(host.EncodeRequest(original))
	if err != nil {
		t.Fatal(err)
	}
	var wire host.ModelRequest
	if err := host.Decode(body, &wire); err != nil {
		t.Fatal(err)
	}
	native := wire.Native()
	if !bytes.Equal(native.Messages[0].Calls[0].Arguments, arguments) || !bytes.Equal(native.Messages[0].ReasoningState, original.Messages[0].ReasoningState) {
		t.Fatal(string(body), native)
	}
	result := hosttest.EncodeResult(tool.Result{Content: arguments, Capture: arguments})
	body, _ = json.Marshal(result)
	var decoded host.ToolResult
	if err := host.Decode(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded.Native().Content, arguments) || !bytes.Equal(decoded.Native().Capture, arguments) {
		t.Fatal(decoded)
	}
}

func TestNativeEventRoundTrip(t *testing.T) {
	original := model.Event{Done: true, ReasoningState: []byte{0, 1, 255}, Calls: []tool.Call{{ID: "p", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 1"}`)}}}
	body, _ := json.Marshal(hosttest.EncodeEvent(original))
	var wire host.ModelEvent
	if err := host.Decode(body, &wire); err != nil {
		t.Fatal(err)
	}
	native := wire.Native()
	if !bytes.Equal(native.ReasoningState, original.ReasoningState) || !bytes.Equal(native.Calls[0].Arguments, original.Calls[0].Arguments) {
		t.Fatal(native)
	}
}
