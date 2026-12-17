// Purpose: Reveal focus-specific shortcuts that do not fit in the two-line footer.
// Pattern: Event-loop overlay with no editor ownership.
// Usage: F1 opens help and returns to the same active editor or list.
// Related: internal/tui/session/keymap.go, internal/tui/session/keys.go, internal/tui/session/render.go.
package session

import (
	"github.com/gdamore/tcell/v3"

	"github.com/keonho-kim/meca/internal/agent/work"
	"github.com/keonho-kim/meca/internal/tui/view"
)

func (a *app) helpKey(e *tcell.EventKey) bool {
	if e.Key() == tcell.KeyF1 {
		a.keyHelp = !a.keyHelp
		a.keyOffset = 0
		return true
	}
	if !a.keyHelp {
		return false
	}
	_, height := a.screen.Size()
	page := max(1, height-2)
	switch e.Key() {
	case tcell.KeyEscape:
		a.keyHelp = false
	case tcell.KeyUp:
		a.keyOffset--
	case tcell.KeyDown:
		a.keyOffset++
	case tcell.KeyPgUp:
		a.keyOffset -= page
	case tcell.KeyPgDn:
		a.keyOffset += page
	case tcell.KeyHome:
		a.keyOffset = 0
	case tcell.KeyEnd:
		a.keyOffset = len(a.helpKeys())
	}
	return true
}

func (a *app) helpKeys() []view.Shortcut {
	if p := a.configPanel; p != nil {
		if p.details != nil {
			return []view.Shortcut{{Key: "Esc/Enter", Label: "Close"}}
		}
		keys := []view.Shortcut{{Key: "↑/↓", Label: "Mode"}, {Key: "Enter", Label: "Save"}, {Key: "Esc", Label: "Cancel"}}
		if p.mode == work.Swarm {
			if p.limit {
				keys[0].Label = "Swarm limit"
				keys = append(keys, view.Shortcut{Key: "Tab/←", Label: "Mode"})
			} else {
				keys = append(keys, view.Shortcut{Key: "Tab/→", Label: "Swarm limit"})
			}
		}
		return keys
	}
	keys := a.screenShortcuts()
	if a.focus().composer() && !a.team.hud.BoardFocused() && !a.textSelection.Active() {
		keys = append(keys, view.Shortcut{Key: "Home/End", Label: "Start/end"}, view.Shortcut{Key: "Ctrl+U", Label: "Clear before cursor"}, view.Shortcut{Key: "Ctrl+K", Label: "Clear after cursor"}, view.Shortcut{Key: "Ctrl+W", Label: "Delete word"})
	}
	return keys
}

func (a *app) renderHelp(w, h int) {
	keys := a.helpKeys()
	a.keyOffset = max(0, min(a.keyOffset, len(keys)-(h-2)))
	normal := tcell.StyleDefault
	view.Text(a.screen, 0, 0, w, a.language.Text("Shortcuts"), normal.Bold(true))
	for i, k := range keys[a.keyOffset:min(len(keys), a.keyOffset+h-2)] {
		x := view.Text(a.screen, 0, i+1, w, k.Key, normal.Bold(true)) + 2
		if x < w {
			view.Text(a.screen, x, i+1, w-x, a.language.Text(k.Label), normal)
		}
	}
	view.Text(a.screen, 0, h-1, w, "F1/Esc "+a.language.Text("Close")+" · ↑↓ · PgUp/PgDn", normal.Dim(true))
}
