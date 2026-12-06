// Purpose: Measure normalized request conversion without network or JSON encoding costs.
// Pattern: Synthetic history projection benchmark.
// Usage: go test ./internal/host -run '^$' -bench BenchmarkHostCodec -benchmem.
// Related: internal/host/codec.go, internal/agent/model/model.go.
package host

import (
	"encoding/json"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	tool "github.com/keonho-kim/meca/internal/agent/tool"
)

func BenchmarkHostCodec(b *testing.B) {
	request := model.Request{ModelID: "fixture"}
	for range 512 {
		request.Messages = append(request.Messages, model.Message{Role: "assistant", Calls: []tool.Call{
			{ID: "one", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 1"}`)},
			{ID: "two", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 2"}`)},
		}})
	}
	wire := EncodeRequest(request)
	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(EncodeRequest(request).Messages) != len(request.Messages) {
				b.Fatal("history lost messages")
			}
		}
	})
	b.Run("native", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if len(wire.Native().Messages) != len(request.Messages) {
				b.Fatal("history lost messages")
			}
		}
	})
}
