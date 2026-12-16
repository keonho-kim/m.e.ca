// Purpose: Verify centered rows reflow with terminal width and preserve exact source copying.
// Pattern: Pure layout contract tests.
// Usage: go test ./internal/tui/viewport -run TestCentered.
// Related: internal/tui/viewport/alignment.go, internal/tui/viewport/viewport.go.
package viewport

import (
	"strings"
	"testing"
)

func TestCenteredRowsReflowAndCopy(t *testing.T) {
	source := "Worked for 01:02:03 | INPUT 120 | OUTPUT 20 | TPS 5.0"
	v := View{Follow: true}
	v.AppendBlock(Block{Text: source, Centered: true, Thinking: true})
	var layout Transcript
	for _, width := range []int{100, 18, 80} {
		var copied strings.Builder
		for _, line := range layout.all(&v, width) {
			copy := line.Copy
			start, end := copy.Row.Offset(copy.Source, 0, false), copy.Row.Offset(copy.Source, width-1, true)
			copied.WriteString(copy.Source[start:end])
		}
		if copied.String() != source {
			t.Fatalf("width %d: copy=%q", width, copied.String())
		}
	}
}

func TestCenteredRowsUseUnicodeCellWidth(t *testing.T) {
	block := Block{Text: "작업 시간 00:01:02", Centered: true}
	line := block.Window(80, 0, block.Count(80))[0]
	padding := strings.Index(line.Text, "작")
	if padding < 0 {
		t.Fatal(line.Text)
	}
	if got := line.Copy.Row.Offset(block.Text, padding, true); got != len("작") {
		t.Fatalf("center padding corrupted hit testing: %d", got)
	}
}
