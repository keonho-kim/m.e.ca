//go:build !tui && !server

// Purpose: Supply deterministic Markdown after browser model discovery and selection.
// Pattern: Local provider response fixture.
// Usage: uiProvider selects this response for the model-selection browser scenario.
// Related: cmd/meca/ui_provider_test.go, webui/e2e/settings/model-selection.cross.spec.ts.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func uiMarkdownReply(w http.ResponseWriter) {
	text := "# Model selection integration\n\n- first\n- second\n\n" +
		"| Check | Result |\n| --- | --- |\n| selection | OK |\n\n```text\nMECA integration\n```"
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
		"delta": map[string]string{"content": text}, "finish_reason": "stop",
	}}})
	fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", body)
	_ = http.NewResponseController(w).Flush()
}
