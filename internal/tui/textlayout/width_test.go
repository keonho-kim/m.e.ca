// Purpose: Verify the fast column count preserves Unicode and control semantics.
// Pattern: Differential layout test.
// Usage: go test ./internal/tui/textlayout.
// Related: internal/tui/textlayout/width.go.
package textlayout

import (
	"testing"

	"github.com/rivo/uniseg"
)

func TestWidthMatchesUnicodeReference(t *testing.T) {
	for _, text := range []string{"", "ASCII text 0123456789", "한글", "a\u0301", "👨‍👩‍👧‍👦 🇰🇷", "\n\t\r\x00\x7f", "some ASCII before 한글", "\xff"} {
		if got, want := Width(text), uniseg.StringWidth(text); got != want {
			t.Fatalf("%q: width=%d; want %d", text, got, want)
		}
	}
}
