// Purpose: Compare full and released-context hydration on the same saved original.
// Pattern: Controlled repository benchmark.
// Usage: go test ./internal/storage/sqlite -run '^$' -bench BenchmarkReleasedContextHydration -benchmem.
// Related: internal/storage/sqlite/context.go, internal/storage/sqlite/context_release.go.
package sqlite

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/processmemory"
)

func BenchmarkReleasedContextHydration(b *testing.B) {
	s := benchmarkPayloadStore(b)
	id := s.Session().ID
	call := tool.Call{ID: "large-code", Name: "codemode", Arguments: json.RawMessage(`{"code":"return 1"}`)}
	if err := s.AppendMessage(b.Context(), id, model.Message{Role: "assistant", Calls: []tool.Call{call}}); err != nil {
		b.Fatal(err)
	}
	if err := s.AppendMessage(b.Context(), id, model.Message{ID: "large-code-result", Role: "tool", ToolCallID: call.ID, ToolName: call.Name, Content: strings.Repeat("verified history result ", 500000)}); err != nil {
		b.Fatal(err)
	}
	for _, condition := range []struct {
		name     string
		released []string
	}{
		{name: "released", released: []string{"large-code-result"}},
		{name: "full"},
	} {
		b.Run(condition.name, func(b *testing.B) {
			b.ReportAllocs()
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			residentBefore, residentErr := processmemory.ResidentBytes()
			retained, err := s.ContextMessagesSelected(b.Context(), id, 0, 64<<20, true, nil, condition.released)
			if err != nil || len(retained) != 2 {
				b.Fatal(err, len(retained))
			}
			runtime.GC()
			runtime.ReadMemStats(&after)
			heapDelta := int64(after.HeapAlloc) - int64(before.HeapAlloc)
			var residentDelta int64
			measuredResident := false
			if residentAfter, err := processmemory.ResidentBytes(); err == nil && residentErr == nil {
				residentDelta = int64(residentAfter) - int64(residentBefore)
				measuredResident = true
			}
			runtime.KeepAlive(retained)
			retained = nil
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				messages, err := s.ContextMessagesSelected(b.Context(), id, 0, 64<<20, true, nil, condition.released)
				if err != nil || len(messages) != 2 {
					b.Fatal(err, len(messages))
				}
			}
			b.StopTimer()
			b.ReportMetric(float64(heapDelta), "heap-live-delta-B")
			if measuredResident {
				b.ReportMetric(float64(residentDelta), "resident-delta-B")
			}
		})
	}
}
