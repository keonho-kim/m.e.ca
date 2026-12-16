// Purpose: Verify projecting an answer preserves its original source.
// Pattern: Presentation contract tests.
// Usage: go test ./internal/tui/transcript -run TestAnswerPreservesSource.
// Related: internal/tui/transcript/messages.go, internal/tui/viewport/block_layout.go.
package transcript

import (
	"testing"
)

func TestAnswerPreservesSource(t *testing.T) {
	for _, text := range []string{"text", "text\n", "text\n\n\n\n", "## Heading\n\nparagraph", "```go\nvar n = 1\n```", "- one\n- two", "한글 😀\n\n", "   \n\t"} {
		block := Answer(text)
		if block.Text != text {
			t.Fatalf("answer projection changed source %q", text)
		}
	}
}
