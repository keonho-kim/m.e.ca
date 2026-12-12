// Purpose: Verify change previews and sparse rendering of dense content.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tui/view.
// Related: internal/tui/view/preview.go, internal/tui/textlayout/wrap.go.
package view

import (
	"context"
	"strings"
	"testing"
)

func TestPreviewChangeClassification(t *testing.T) {
	preview := "--- file\n+++ file\n@@ -1,1 +1,1 @@\n---content\n+++content\n context\n"
	for _, isDiff := range []bool{true, false} {
		layout, err := BuildPreview(context.Background(), preview, 80, isDiff)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range layout.Window(0, layout.Count()) {
			var want byte
			if isDiff && (row.Text == "---content" || row.Text == "+++content") {
				want = row.Text[0]
			}
			if row.Change != want {
				t.Fatalf("row %q: change=%q, want %q", row.Text, row.Change, want)
			}
		}
	}
}

func TestSparsePreviewDenseNewlines(t *testing.T) {
	layout, err := BuildPreview(t.Context(), strings.Repeat("\n", 256<<10), 80, false)
	if err != nil {
		t.Fatal(err)
	}
	if layout.Count() != 1+(256<<10) || len(layout.index) > 1025 {
		t.Fatal(layout.Count(), len(layout.index))
	}
	if rows := layout.Window(250000, 12); len(rows) != 12 {
		t.Fatal(len(rows))
	}
}

func TestSparsePreviewWrappedDiffResume(t *testing.T) {
	source := "@@ -1 +1 @@\n+" + strings.Repeat("x", 4096) + "\ncontext"
	layout, err := BuildPreview(t.Context(), source, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	rows := layout.Window(300, 2)
	if len(rows) != 2 || rows[0].Change != '+' || rows[1].Change != '+' {
		t.Fatal(rows)
	}
}
