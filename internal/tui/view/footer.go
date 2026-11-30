// Purpose: Measure and render model status above one or two bottom keyboard-hint rows.
// Pattern: Immutable per-frame presentation plan.
// Usage: The session creates a FooterLayout and shares its Rows and Draw results.
// Related: internal/tui/view/header.go, internal/tui/view/keymap.go, internal/tui/session/render.go.
package view

import "github.com/gdamore/tcell/v3"

type FooterLayout struct {
	keys  KeymapLayout
	rows  int
	width int
}

func LayoutFooter(shortcuts []Shortcut, width, height int) FooterLayout {
	if height <= 0 {
		return FooterLayout{}
	}
	// Keep two body rows available for the activity line and composer.
	keyRows := min(MaxKeymapRows, max(0, height-3))
	keys := LayoutKeymap(shortcuts, width, keyRows)
	return FooterLayout{keys: keys, rows: 1 + keys.Rows(), width: width}
}

func (l FooterLayout) Rows() int { return l.rows }

func (l FooterLayout) Draw(screen tcell.Screen, status Status, y int) {
	if l.rows > 0 {
		statusLine(screen, status, y, l.width)
		l.keys.Draw(screen, y+1)
	}
}
