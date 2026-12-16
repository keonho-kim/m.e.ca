// Purpose: Inspect a bounded history of public Swarm updates without changing the chat draft.
// Pattern: Event-loop-owned selection over immutable assignment snapshots.
// Usage: Swarm keeps the board above chat. F2 moves keyboard focus between activity and the draft.
// Related: internal/tui/view/swarm.go, internal/tui/session/render.go, internal/tui/session/keys.go.
package view

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/keonho-kim/meca/internal/agent/work"
	"github.com/keonho-kim/meca/internal/tui/markdown"
	"github.com/keonho-kim/meca/internal/tui/textlayout"
)

const activityLimit = 48

type boardEntry struct {
	slot     int
	at       string
	row      work.Assignment
	progress []markdown.Span
}

type swarmBoard struct {
	entries                                 []boardEntry
	focused                                 bool
	showDone                                bool
	targets                                 []int
	activityStart, firstEntry               int
	rosterOffset, rosterOverflow, rosterEnd int
	roster                                  int // One-based assignment selected with Tab. Zero selects the activity list.
	detail                                  *boardDetail
	offset                                  int // Distance from the newest entry. Zero follows incoming notices.
}

func (b *swarmBoard) record(i int, row work.Assignment) {
	if len(b.entries) == activityLimit {
		copy(b.entries, b.entries[1:])
		b.entries = b.entries[:activityLimit-1]
	}
	if b.offset > 0 || b.detail != nil {
		b.offset = min(b.offset+1, len(b.entries))
	}
	at := row.Time
	if row.Revision > 1 {
		at = time.Now().Format("15:04:05")
	}
	b.entries = append(b.entries, boardEntry{slot: i, at: at, row: row, progress: previewMarkdown(row.Progress)})
}

func (h *SwarmHUD) Sync(rows []work.Assignment) {
	if len(rows) == 0 {
		return
	}
	replace := len(rows) != len(h.rows) || rows[0].ID != h.rows[0].ID
	h.Apply(work.AssignmentUpdate{Replace: replace, Rows: rows})
}

func (h SwarmHUD) BoardFocused() bool { return h.board.focused }

// moveSelection keeps the current focus when scrolling with the pointer.
func (h *SwarmHUD) moveSelection(delta int) {
	if h.board.roster > 0 {
		h.board.roster = max(1, min(h.board.roster+delta, len(h.rows)))
		return
	}
	h.board.moveActivity(delta)
}

func (b *swarmBoard) moveActivity(delta int) {
	b.offset = max(0, min(b.offset-delta, len(b.entries)-1))
}

func (h *SwarmHUD) BoardKey(key tcell.Key) bool {
	b := &h.board
	if key == tcell.KeyF2 && b.detail == nil && len(b.entries) > 0 {
		b.focused = !b.focused
		b.roster = 0
		return true
	}
	if b.detail != nil {
		return h.detailKey(key)
	}
	if !b.focused {
		return false
	}
	switch key {
	case tcell.KeyEscape:
		b.focused = false
		b.roster = 0
	case tcell.KeyTab:
		if b.roster == 0 {
			b.roster = 1
		} else {
			b.roster = 0
		}
	case tcell.KeyEnter:
		if b.roster > 0 {
			h.expand(b.roster - 1)
		} else if len(b.entries) > 0 {
			h.expand(b.entries[len(b.entries)-1-b.offset].slot)
		}
	case tcell.KeyUp:
		h.moveSelection(-1)
	case tcell.KeyDown:
		h.moveSelection(1)
	case tcell.KeyHome:
		h.moveSelection(-activityLimit)
	case tcell.KeyEnd:
		h.moveSelection(activityLimit)
	}
	return true
}

// Draw only visible columns. On smaller terminals omit the time before
// shrinking the status column. Text handles wide glyphs and combining marks.
func (h *SwarmHUD) drawSwarmRow(screen tcell.Screen, a Activity, y, width, columns int, item boardEntry, roster, selected bool) {
	h.board.targets[y] = item.slot + 1
	row := item.row
	state := statusFor(row)
	label := activityLabel(a, row, state.key)
	x := swarmInset(width)
	width -= x
	field := func(cells int, value string, style tcell.Style) {
		if x < width {
			Text(screen, x, y, min(cells, width-x), value, style)
		}
		x += cells + 1
	}
	if selected {
		field(1, "▸", swarmAccent)
	} else {
		field(1, state.mark, state.style)
	}
	if width >= 54 {
		field(8, item.at, swarmMuted)
	}
	field(3, fmt.Sprintf("#%d", item.slot+1), tcell.StyleDefault.Bold(true))
	if roster && width >= 34 {
		field(6, childMode(row.Mode), tcell.StyleDefault)
	}
	statusWidth := min(columns, max(8, width/4), 20)
	field(statusWidth, label, state.style)
	body := h.previews[item.slot]
	if !roster && len(item.progress) > 0 {
		body = item.progress
	}
	if x < width {
		styledText(screen, x, y, width-x, body, tcell.StyleDefault)
	}
}

func section(screen tcell.Screen, y, width int, title string, style tcell.Style) {
	x := swarmInset(width)
	width -= x
	x += Text(screen, x, y, width-x, title+" ", style)
	if x < width {
		screen.FillArea(x, y, width-x, 1, '─', swarmMuted)
	}
}

func (h *SwarmHUD) draw(screen tcell.Screen, width int, layout ComposerLayout, a Activity) {
	height := layout.SwarmRows
	if height == 0 {
		return
	}
	b := &h.board
	b.activityStart, b.rosterEnd = 0, 0
	// Keep a clear line between the board footer and the parent's first line.
	if height >= 7 {
		height--
	}
	if cap(b.targets) < height+1 {
		b.targets = make([]int, height+1)
	} else {
		b.targets = b.targets[:height+1]
		clear(b.targets)
	}
	lang := a.Language.Text
	h.drawSummary(screen, a, width)
	if height < 2 {
		return
	}
	footer := "MECA"
	if len(b.entries) > 0 {
		hint := "F2 " + lang("Activity")
		if b.focused {
			hint = "↑↓ · Enter · Tab · End · Esc"
			if width >= 72 {
				if b.roster > 0 {
					hint = "↑↓ · Enter ↗ · Tab " + lang("Activity") + " · Esc " + lang("Back")
				} else {
					hint = "↑↓ · Enter ↗ · Tab " + lang("Assignments") + " · End " + lang("Follow") + " · Esc " + lang("Back")
				}
			}
		}
		if b.detail != nil {
			hint = "↑ ↓ · PgUp PgDn · Esc " + lang("Swarm collapse")
		}
		footer += "  ·  " + hint
	}
	section(screen, height, width, footer, swarmMuted)
	if len(b.entries) == 0 || height < 3 {
		return
	}
	if b.detail != nil {
		h.drawDetail(screen, width, height, a)
		return
	}
	selected := len(b.entries) - 1 - b.offset
	rosterRows := min(swarmWindow, h.rosterCount(), max(1, height-4))
	if b.roster == 0 && b.focused && height < rosterRows+5 {
		rosterRows = 0
	}

	y := h.drawRoster(screen, width, 2, rosterRows, a)
	if y >= height {
		return
	}
	if height-y >= min(swarmWindow, len(b.entries))+2 {
		y++
	}
	if height-y >= 2 {
		title := fmt.Sprintf("%s  %d/%d", lang("Activity"), selected+1, len(b.entries))
		if b.offset == 0 && width >= 36 {
			title += " · " + lang("Follow")
		}
		style := tcell.StyleDefault.Bold(true)
		if b.focused && b.roster == 0 {
			style = swarmAccent
		}
		section(screen, y, width, title, style)
		y++
	}
	visible := min(swarmWindow, height-y)
	first := max(0, selected-visible+1)
	end := min(len(b.entries), first+visible)
	columns := 0
	for _, entry := range b.entries[first:end] {
		columns = max(columns, textlayout.Width(activityLabel(a, entry.row, statusFor(entry.row).key)))
	}
	b.activityStart, b.firstEntry = y, first
	for i := first; i < end; i++ {
		h.drawSwarmRow(screen, a, y, width, columns, b.entries[i], false, b.roster == 0 && i == selected)
		y++
	}
}
