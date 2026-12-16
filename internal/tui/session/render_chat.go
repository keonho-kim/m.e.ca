// Purpose: Project viewport and streaming values while reserving composer and candidate rows.
// Pattern: Presentation renderer.
// Usage: Called by render; scrolling uses the same reserved transcript height.
// Related: internal/tui/session/render.go, internal/tui/session/render_hints.go, internal/tui/view/input.go, internal/tui/viewport/viewport.go.
package session

import (
	"github.com/keonho-kim/meca/internal/tui/input"
	"github.com/keonho-kim/meca/internal/tui/view"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func (a *app) chatHeight(width, height int) int {
	_, layout, _ := a.chatComposer(width, height)
	return layout.TranscriptRows
}

func (a *app) chatComposer(width, height int) (input.Window, view.ComposerLayout, []string) {
	window := a.composerWindow(width, min(a.opts.Config.UI.InputMaxLines, max(1, height-1)))
	references := a.selectedReferenceLines(width, height-len(window.Rows)-2)
	if a.team.swarm && a.opts.Team != nil {
		jobs := a.opts.Team.Assignments()
		rows := min(len(jobs), max(0, height-len(window.Rows)-len(references)-5))
		references = append(references, jobs[:rows]...)
	}
	return window, view.Composer(len(window.Rows), height, a.candidates(), a.composerNotice(), len(references)), references
}

func (a *app) renderChat(width, height int) {
	a.headerTitle = ""
	transcript := a.chatLayout(view.TranscriptWidth(width))
	window, layout, references := a.chatComposer(width, height)
	a.inputRegion = inputRegion{editor: &a.compose.editor, window: window, y: layout.InputY, width: width, revision: a.compose.editor.Revision()}
	available := layout.TranscriptRows
	a.revealPending(transcript, available)
	start := transcript.Start(&a.chat.output, available)
	lines := transcript.Window(start, available)
	a.loadToolDetail(transcript)
	if a.scrollbar.x != width-1 {
		a.scrollbar.dragging = false
	}
	a.scrollbar.x, a.scrollbar.y = width-1, 1
	a.scrollbar.bar = viewport.NewScrollbar(transcript.Count(), available, start)
	if !a.scrollbar.bar.Visible() {
		a.scrollbar.dragging = false
	}
	if a.chat.selectedTranscript != nil && (a.textSelection.Active() || a.textSelection.Dragging()) {
		lines = a.chat.selectedTranscript
	}
	view.Chat(a.screen, view.ChatDisplay{Notice: a.composerNotice(), Activity: a.activity(), Usage: a.chat.displayTokens(), Lines: lines, FocusedID: a.chat.chatProjection.focusedID, Scrollbar: a.scrollbar.bar, Input: window, References: references, Layout: layout, Candidates: a.candidates()}, width)
	a.captureChatSources(lines, available)
}
