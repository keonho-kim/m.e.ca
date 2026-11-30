// Purpose: Classify unchanged composer drafts once while validating every actual submission.
// Pattern: Revision-bound input projection with context-dependent command routing.
// Usage: Keyboard hints read previewInput; submission calls inputCommand.
// Related: internal/tui/session/keymap.go, internal/tui/session/commands.go, internal/tui/input/editor.go.
package session

import "github.com/keonho-kim/meca/internal/commands"

type inputClassification struct {
	revision uint64
	kind     commands.Kind
	ready    bool
	valid    bool
}

func (a *app) previewInput() (commands.Kind, bool) {
	preview := &a.compose.classification
	revision := a.compose.editor.Revision()
	if !preview.ready || preview.revision != revision {
		command, err := commands.Parse(a.compose.editor.String())
		*preview = inputClassification{revision: revision, kind: command.Kind, ready: true, valid: err == nil}
	}
	return a.inputKind(preview.kind), preview.valid
}

func (a *app) inputCommand() (commands.Command, error) {
	command, err := commands.Parse(a.compose.editor.String())
	if err == nil {
		kind := a.inputKind(command.Kind)
		if command.Kind == commands.Quit && kind == commands.Message {
			command.Argument = a.compose.editor.String()
		}
		command.Kind = kind
	}
	return command, err
}

func (a *app) inputKind(kind commands.Kind) commands.Kind {
	if kind == commands.Empty && len(a.compose.images) > 0 {
		return commands.Message
	}
	if kind == commands.Quit && a.page == "files" && a.files.browser.Input {
		return commands.Message
	}
	return kind
}
