// Purpose: Route exit confirmation and skill choices.
// Pattern: Presentation command routing.
// Usage: Generic menu keys call choose after the highlighted choice is confirmed.
// Related: internal/tui/session/menu_keys.go, internal/tui/session/commands.go.
package session

func (a *app) choose() {
	switch a.page {
	case "skills":
		a.chooseSkill()
	case "quit":
		if a.choice == 1 {
			a.requestExit()
		} else {
			a.page = "chat"
		}
	}
}
