// Purpose: Select a new or persisted conversation and revalidate existing project directories.
// Pattern: Startup presentation flow.
// Usage: Called by cmd/meca with a project-filtered or global conversation query.
// Related: internal/storage/sqlite/conversations.go, internal/commands/startup/parse.go, internal/tui/view/styles.go, internal/tui/view/keymap.go.
package startup

import (
	"context"

	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/keonho-kim/meca/internal/commands"
	"github.com/keonho-kim/meca/internal/commands/startup"
	"github.com/keonho-kim/meca/internal/config"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
	"github.com/keonho-kim/meca/internal/tui/input"
	"github.com/keonho-kim/meca/internal/tui/locale"
	"github.com/keonho-kim/meca/internal/tui/view"
	"github.com/rivo/uniseg"
)

type Conversations func(context.Context, int, int) ([]sessionstate.Conversation, error)

// Pages retains one picker-owned snapshot and serves pages without further I/O.
func Pages(snapshot []sessionstate.Conversation) Conversations {
	return func(ctx context.Context, offset, limit int) ([]sessionstate.Conversation, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if offset < 0 || limit < 1 || limit > 100 {
			return nil, faults.Errorf(diagcatalog.StartupInvalidConversationPage)
		}
		start := min(offset, len(snapshot))
		return snapshot[start : start+min(limit, len(snapshot)-start)], nil
	}
}

// Select returns newConversation with an empty ID when the first entry is chosen.
func Select(ctx context.Context, screen tcell.Screen, load Conversations, newConversation sessionstate.Session, preference config.Language) (sessionstate.Session, bool, error) {
	lang := locale.Resolve(ctx, preference)
	events := screen.EventQ()
	offset, index := 0, -1
	status, typed := "", ""
	conversations, err := load(ctx, offset, 100)
	if err != nil {
		return sessionstate.Session{}, false, err
	}
	for {
		screen.Clear()
		w, totalHeight := screen.Size()
		shortcuts := []view.Shortcut{{Key: "Ctrl+C", Label: "Exit"}, {Key: "↑/↓", Label: "Select"}, {Key: "Enter", Label: "Select"}, {Key: "Esc", Label: "Cancel"}}
		for i := range shortcuts {
			shortcuts[i].Label = lang.Text(shortcuts[i].Label)
		}
		footer := view.LayoutKeymap(shortcuts, w, min(view.MaxKeymapRows, max(0, totalHeight-5)))
		h := totalHeight - footer.Rows()
		view.Text(screen, 0, 0, w, lang.Text("Choose conversation"), tcell.StyleDefault)
		first := 0
		if offset == 0 {
			first = -1
		}
		start := max(first, index-max(1, h-5)+1)
		for i := start; i < len(conversations) && i-start < h-4; i++ {
			if i == -1 {
				view.Text(screen, 0, 2+i-start, w, lang.Text("New conversation"), view.SelectionStyle(i == index))
				continue
			}
			c := conversations[i]
			style := view.SelectionStyle(i == index)
			title := strings.ReplaceAll(c.Summary, "\n", " ")
			if title == "" {
				title = lang.Text("New conversation")
			}
			if c.Unavailable != "" {
				title = "[Unavailable] " + title
			}
			if uniseg.StringWidth(title) > w/3 {
				r := []rune(title)
				title = string(r[:min(len(r), w/3)])
			}
			view.Text(screen, 0, 2+i-start, w, title+" │ "+c.DisplayRoot+" │ "+c.Updated, style)
		}
		if status != "" {
			view.Text(screen, 0, h-1, w, status, tcell.StyleDefault)
		}
		footer.Draw(screen, h)
		screen.Show()
		select {
		case <-ctx.Done():
			return sessionstate.Session{}, false, nil
		case event := <-events:
			switch e := event.(type) {
			case *tcell.EventResize:
				screen.Sync()
			case *tcell.EventKey:
				if input.ExitKey(e) {
					return sessionstate.Session{}, false, nil
				}
				switch e.Key() {
				case tcell.KeyEscape:
					return sessionstate.Session{}, false, nil
				case tcell.KeyRune:
					typed += e.Str()
					if typed == ":q" {
						return sessionstate.Session{}, false, nil
					}
					if !strings.HasPrefix(":q", typed) && len(commands.Suggestions(typed, lang.Text)) == 0 {
						typed = ""
					}
				case tcell.KeyUp:
					if index > first {
						index--
					} else if offset > 0 {
						offset = max(0, offset-100)
						conversations, err = load(ctx, offset, 100)
						if err != nil {
							return sessionstate.Session{}, false, err
						}
						index = max(0, len(conversations)-1)
					}
				case tcell.KeyDown:
					if index < len(conversations)-1 {
						index++
					} else if len(conversations) == 100 {
						next, queryErr := load(ctx, offset+100, 100)
						if queryErr != nil {
							return sessionstate.Session{}, false, queryErr
						}
						if len(next) > 0 {
							offset += 100
							conversations = next
							index = 0
						}
					}
				case tcell.KeyEnter:
					command, parseErr := commands.Parse(typed)
					if parseErr == nil && command.Kind == commands.Exit {
						return sessionstate.Session{}, false, nil
					}
					if typed == ":q" {
						return sessionstate.Session{}, false, nil
					}
					if index == -1 {
						return newConversation, true, nil
					}
					if len(conversations) == 0 {
						continue
					}
					if reason := conversations[index].Unavailable; reason != "" {
						status = reason
						continue
					}
					selected := conversations[index].Session
					project, _, pathErr := startup.ResolveProject(selected.ProjectRoot, selected.ProjectRoot)
					if pathErr != nil {
						status = pathErr.Error()
						continue
					}
					if project != selected.ProjectRoot {
						status = lang.Text("Project location changed; refusing to replace the original root")
						continue
					}
					return selected, true, nil
				}
			case *tcell.EventError:
				return sessionstate.Session{}, false, faults.Errorf(diagcatalog.StartupTerminal, e)
			}
		}
	}
}
