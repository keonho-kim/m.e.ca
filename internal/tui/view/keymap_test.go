// Purpose: Verify shortcut group layout and bounds.
// Pattern: Feature-level behavior tests.
// Usage: go test ./internal/tui/view.
// Related: internal/tui/view/keymap.go, internal/tui/session/keymap.go.
package view

import (
	"reflect"
	"slices"
	"testing"

	"github.com/rivo/uniseg"
)

func TestKeymapLayoutOrderAndBounds(t *testing.T) {
	hints := []Shortcut{{"↑/↓", "선택"}, {"Enter", "실행"}, {"Shift+Enter", "줄바꿈"}, {"Esc", "닫기"}, {"Ctrl+C", "종료"}, {"!", "명령"}}
	original := append([]Shortcut(nil), hints...)
	for _, width := range []int{80, 40, 24, 12} {
		rows := keymapLines(hints, width, 1)
		if len(rows) != 1 || rows[0][0].Key != "Ctrl+C" {
			t.Fatalf("%d: %v", width, rows)
		}
		cells := 0
		for i, s := range rows[0] {
			if i > 0 {
				cells += 2
			}
			cells += uniseg.StringWidth(s.Key)
			if s.Label != "" {
				cells += 1 + uniseg.StringWidth(s.Label)
			}
		}
		if cells > width {
			t.Fatalf("clipped hint: %d > %d", cells, width)
		}
		if width >= 24 && rows[0][1].Key != "Esc" {
			t.Fatal("dismiss hint omitted")
		}
	}
	if !reflect.DeepEqual(hints, original) {
		t.Fatal("renderer mutated shortcut state")
	}
}

func TestKeymapGroups(t *testing.T) {
	keys := []Shortcut{{"PgUp/PgDn", "Scroll"}, {"Ctrl+U", "Clear before cursor"}, {"↑/↓", "Select"}, {"Enter", "Apply"}, {"Ctrl+C", "Exit"}, {"Esc", "Cancel"}}
	rows := keymapLines(keys, 64, 2)
	if len(rows) != 2 {
		t.Fatalf("expected two rows: %+v", rows)
	}
	for i, want := range [][]string{{"Ctrl+C", "Esc", "Enter", "↑/↓"}, {"Ctrl+U", "PgUp/PgDn"}} {
		var got []string
		for _, hint := range rows[i] {
			got = append(got, hint.Key)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("row %d keys=%v; want %v", i, got, want)
		}
	}
	if rows := keymapLines(keys, 160, 2); len(rows) != 1 {
		t.Fatalf("fitting hints were unnecessarily split: %+v", rows)
	}
	if rows := keymapLines(keys, 64, 1); len(rows) != 1 || rows[0][3].Key != "↑/↓" {
		t.Fatalf("short screen lost primary navigation: %+v", rows)
	}
}
