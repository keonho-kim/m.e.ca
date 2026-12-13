// Purpose: Project remaining menus and execution-execution preview scroll positions.
// Pattern: Presentation projection.
// Usage: Session rendering supplies exit and completion choices to view.Menu.
// Related: internal/tui/view/menu.go, internal/tui/view/preview.go.
package session

import (
	"github.com/keonho-kim/meca/internal/tui/view"
)

func (a *app) renderMenu(w, h int) {
	if a.page == "mcp" {
		a.renderMCP(w, h)
		return
	}
	if a.page == "skills" {
		a.renderSkills(w, h)
		return
	}
	display := view.MenuDisplay{Activity: a.activity(), Usage: a.chat.displayTokens(), Title: a.language.Text(a.page), Choices: append([]string(nil), a.choices...), Selected: a.choice, Status: a.status, Command: a.menuInput.String()}
	for i, label := range display.Choices {
		display.Choices[i] = a.language.Text(label)
	}

	a.headerTitle = display.Title
	view.Menu(a.screen, display, w, h)
}
