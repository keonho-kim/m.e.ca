// Purpose: Select a new or persisted conversation and revalidate existing project directories.
// Pattern: Startup presentation flow.
// Usage: Called by cmd/meca with a project-filtered or global conversation query.
// Related: internal/storage/sqlite/conversations.go, internal/commands/startup/parse.go, internal/tui/view/styles.go, internal/tui/view/keymap.go.
package startup

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/rivo/uniseg"

	"github.com/keonho-kim/meca/internal/commands"
	"github.com/keonho-kim/meca/internal/commands/startup"
	"github.com/keonho-kim/meca/internal/config"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
	"github.com/keonho-kim/meca/internal/tui/input"
	"github.com/keonho-kim/meca/internal/tui/locale"
	"github.com/keonho-kim/meca/internal/tui/view"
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

// Catalog contains the operations available in the interactive picker.
type Catalog struct {
	Branch func(context.Context, sessionstate.Conversation, int) (sessionstate.Session, error)
	Find   func(context.Context, string) ([]sessionstate.Conversation, error)
	Save   func(context.Context, sessionstate.Conversation) error
}

func Select(ctx context.Context, screen tcell.Screen, load Conversations, newConversation sessionstate.Session, preference config.Language, catalog ...Catalog) (sessionstate.Session, bool, error) {
	var filter, titleEditor input.Editor
	renaming := false
	branchBack := -1
	searching := false
	original := load
	lang := locale.Resolve(ctx, preference)
	events := screen.EventQ()
	offset, index := 0, -1
	status, typed := "", ""
	conversations, err := load(ctx, offset, 100)
	if err != nil {
		return sessionstate.Session{}, false, err
	}
	var actions Catalog
	if len(catalog) > 0 {
		actions = catalog[0]
	}
	for {
		screen.Clear()
		w, totalHeight := screen.Size()
		selected := index >= 0 && index < len(conversations) && conversations[index].Unavailable == ""
		shortcuts := pickerKeys(lang, actions, selected, renaming, branchBack >= 0)
		footer := view.LayoutKeymap(shortcuts, w, min(view.MaxKeymapRows, max(0, totalHeight-5)))
		h := totalHeight - footer.Rows()
		view.Text(screen, 0, 0, w, lang.Text("Choose conversation"), tcell.StyleDefault)
		if searching {
			view.Text(screen, 0, 1, w, "/ "+filter.String(), tcell.StyleDefault)
		}
		if renaming {
			view.Text(screen, 0, 1, w, "Title: "+titleEditor.String(), tcell.StyleDefault)
		}
		first := 0
		if offset == 0 && !searching {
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
			if c.Pinned {
				title = "★ " + title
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
		if branchBack >= 0 && status == "" {
			view.Text(screen, 0, h-1, w, fmt.Sprintf("Branch · %d answers back · ↑/↓ · Enter · Esc", branchBack), tcell.StyleDefault)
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
				if !e.Pressed() {
					continue
				}
				e = input.NormalizeKey(e)
				if input.ExitKey(e) {
					return sessionstate.Session{}, false, nil
				}
				if selected {
					row := conversations[index]
					if branchBack >= 0 {
						status = ""
						switch e.Key() {
						case tcell.KeyEscape:
							branchBack = -1
						case tcell.KeyUp:
							branchBack++
						case tcell.KeyDown:
							branchBack = max(0, branchBack-1)
						case tcell.KeyEnter:
							selected, err := actions.Branch(ctx, row, branchBack)
							if err == nil {
								return selected, true, nil
							}
							status = err.Error()
						}
						continue
					}
					if actions.Branch != nil && !renaming && input.ControlKey(e, tcell.KeyCtrlB) {
						branchBack = 0
						status = ""
						continue
					}
					if actions.Save != nil && !renaming && input.ControlKey(e, tcell.KeyCtrlR) {
						renaming = true
						titleEditor.Set("")
						status = ""
						continue
					}
					if renaming && e.Key() == tcell.KeyEscape {
						renaming = false
						continue
					}
					if renaming && e.Key() != tcell.KeyEnter {
						if e.Key() != tcell.KeyRune || titleEditor.Len() < 80 {
							input.EditKey(&titleEditor, e)
						}
						continue
					}
					if renaming || actions.Save != nil && input.ControlKey(e, tcell.KeyCtrlP) {
						if renaming {
							row.Summary = strings.TrimSpace(titleEditor.String())
						} else {
							row.Pinned = !row.Pinned
							row.Summary = strings.Join(strings.Fields(row.Summary), " ")
							if row.Summary == "" {
								row.Summary = lang.Text("New conversation")
							}
						}
						if err := actions.Save(ctx, row); err != nil {
							status = err.Error()
							continue
						}
						renaming = false
						status = ""
						conversations[index] = row
						continue
					}
				}
				if actions.Find != nil && input.ControlKey(e, tcell.KeyCtrlF) {
					searching = true
					typed = ""
					index = 0
					continue
				}
				if searching && e.Key() != tcell.KeyUp && e.Key() != tcell.KeyDown && e.Key() != tcell.KeyEnter {
					if e.Key() == tcell.KeyEscape {
						filter.Set("")
						searching = false
						load = original
						index = -1
					} else {
						if e.Key() != tcell.KeyRune || filter.Len() < 128 {
							input.EditKey(&filter, e)
						}
						rows, filterErr := actions.Find(ctx, filter.String())
						if filterErr != nil {
							return sessionstate.Session{}, false, filterErr
						}
						load = Pages(rows)
						index = 0
					}
					status = ""
					offset = 0
					conversations, err = load(ctx, 0, 100)
					if err != nil {
						return sessionstate.Session{}, false, err
					}
					continue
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
				case tcell.KeyHome:
					index = first
				case tcell.KeyEnd:
					index = max(first, len(conversations)-1)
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

func pickerKeys(lang locale.Language, actions Catalog, selected, renaming, branching bool) []view.Shortcut {
	keys := []view.Shortcut{{Key: "Ctrl+C", Label: "Exit"}, {Key: "Esc", Label: "Cancel"}}
	switch {
	case renaming:
		keys = append(keys, view.Shortcut{Key: "Enter", Label: "Save"})
	case branching:
		keys = append(keys, view.Shortcut{Key: "Enter", Label: "Branch"}, view.Shortcut{Key: "↑/↓", Label: "Select"})
	default:
		keys = append(keys, view.Shortcut{Key: "Enter", Label: "Select"}, view.Shortcut{Key: "↑/↓", Label: "Select"})
		if actions.Find != nil {
			keys = append(keys, view.Shortcut{Key: "Ctrl+F", Label: "Search"})
		}
		if selected && actions.Save != nil {
			keys = append(keys, view.Shortcut{Key: "Ctrl+R", Label: "Rename"}, view.Shortcut{Key: "Ctrl+P", Label: "Pin"})
		}
		if selected && actions.Branch != nil {
			keys = append(keys, view.Shortcut{Key: "Ctrl+B", Label: "Branch"})
		}
	}
	for i := range keys {
		keys[i].Label = lang.Text(keys[i].Label)
	}
	return keys
}
