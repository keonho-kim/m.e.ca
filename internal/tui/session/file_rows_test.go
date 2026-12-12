// Purpose: Verify file selections and directory names remain visible as focus changes.
// Pattern: Virtual terminal presentation contract tests.
// Usage: go test ./internal/tui/session -run TestFileRows.
// Related: internal/tui/session/render_files.go, internal/tui/view/files.go.
package session

import (
	"strings"
	"testing"

	"github.com/keonho-kim/meca/internal/fileview"
)

func TestFileRowsPreserveSelectedPaths(t *testing.T) {
	a := screenFixture(t)
	a.page = "files"
	a.files.browser.Open(".", []fileview.Entry{{Name: "src", Directory: true}, {Name: "server.go"}, {Name: "문서", Directory: true}, {Name: "설명.md"}}, false)
	a.files.browser.Selected["src/"] = true
	a.files.browser.Selected["설명.md"] = true
	for _, focus := range []int{0, 1} {
		a.files.browser.Current().Index = focus
		a.render()
		for i, want := range []string{"[x] src/", "[ ] server.go", "[ ] 문서/", "[x] 설명.md"} {
			y := 3 + i
			if got := strings.TrimSpace(screenLine(a.screen, y, a.opts.Config.UI.ColumnWidth)); got != want {
				t.Fatalf("row %d: %q; want %q", i, got, want)
			}
		}
	}
}
