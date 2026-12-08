// Purpose: Measure bounded context-status selection and release validation over long histories.
// Pattern: Controlled request benchmark.
// Usage: go test ./internal/agent/run -run '^$' -bench BenchmarkContextToolPreparation -benchmem.
// Related: internal/agent/run/context_tools.go, internal/agent/memory/tools.go.
package run

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/keonho-kim/meca/internal/agent/memory"
	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/tool"
)

func BenchmarkContextToolPreparation(b *testing.B) {
	messages := make([]model.Message, 5000)
	content := strings.Repeat("saved result ", 400)
	for i := range messages {
		messages[i] = model.Message{ID: "result-" + strconv.Itoa(i), Role: "tool", ToolName: "codemode", Content: content}
	}
	s := &execution{runner: Runner{Session: "benchmark"}, statistics: runStatistics{started: time.Now()}, limits: DefaultLimits(), messages: messages}
	for _, call := range []tool.Call{
		{Name: memory.StatusTool, Arguments: json.RawMessage(`{}`)},
		{Name: memory.ReleaseTool, Arguments: json.RawMessage(`{"message_ids":["result-0","result-4999"]}`)},
	} {
		b.Run(call.Name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				operation, err := s.prepareContextTool(call)
				if err != nil || operation == nil {
					b.Fatal(err)
				}
			}
		})
	}
}
