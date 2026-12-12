// Purpose: Verify large terminal originals page, mask secrets and release their compressed view on folding.
// Pattern: Real-store virtual-terminal acceptance tests.
// Usage: go test -race ./internal/tui/session -run TestLargeOriginal.
// Related: internal/tui/session/original_document.go, internal/tui/session/tool_details.go.
package session

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/agent/tool"
	"github.com/keonho-kim/meca/internal/storage/content"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func TestLargeOriginalPagesAndReleasesOnFold(t *testing.T) {
	a := fixture(t)
	if err := a.opts.Vault.Remember("original-secret"); err != nil {
		t.Fatal(err)
	}
	output, err := json.Marshal(map[string]any{"Stdout": "original-secret " + strings.Repeat("한글 original output\n", 100000), "ExitCode": 0})
	if err != nil {
		t.Fatal(err)
	}
	event := record.Event{Kind: "tool_succeeded", CallID: "large", Text: "Command completed", Call: &tool.Call{ID: "large", Name: "execute_command", Arguments: json.RawMessage(`{"command":"inspect"}`)}, Output: output}
	if err := a.opts.Store.RecordEvent(a.ctx, a.opts.Session.ID, event); err != nil {
		t.Fatal(err)
	}
	if err := a.loadHistory(); err != nil {
		t.Fatal(err)
	}
	expandVisibleDetails(t, a)
	block := a.chat.output.Blocks[0]
	if block.DetailPages < 2 || len(block.Details) > originalPageBytes+256 || !strings.Contains(block.Details, "[redacted]") || strings.Contains(block.Details, "original-secret") {
		t.Fatalf("invalid first page: pages=%d bytes=%d prefix=%q", block.DetailPages, len(block.Details), block.Details[:min(100, len(block.Details))])
	}
	cached := a.chat.original
	if cached == nil {
		t.Fatal("verified large original was not retained as a bounded document")
	}
	a.render()
	a.keyEvent(tcell.NewEventKey(tcell.KeyPgDn, "", tcell.ModCtrl))
	settleVisibleDetails(t, a)
	block = a.chat.output.Blocks[0]
	if block.DetailPage != 1 || a.chat.original != cached || !strings.Contains(block.Details, "original output") {
		t.Fatal("next page lost its cached source or page", block.DetailPage)
	}
	a.render()
	a.keyEvent(tcell.NewEventKey(tcell.KeyPgUp, "", tcell.ModCtrl))
	settleVisibleDetails(t, a)
	if a.chat.output.Blocks[0].DetailPage != 0 {
		t.Fatal("previous page failed")
	}
	a.page = "files"
	a.render()
	if a.chat.original != nil || cached.document.Cached() {
		t.Fatal("leaving chat retained the original document")
	}
	a.page = "chat"
	a.render()
	a.keyEvent(tcell.NewEventKey(tcell.KeyPgDn, "", tcell.ModCtrl))
	settleVisibleDetails(t, a)
	cached = a.chat.original
	if cached == nil {
		t.Fatal("paging after returning to chat failed to restore the original")
	}
	a.toggleToolDetails()
	if a.chat.original != nil || cached.document.Cached() {
		t.Fatal("fold retained the original document")
	}
}

func TestLargeOriginalRejectsLateHiddenResult(t *testing.T) {
	a := fixture(t)
	a.chat.output.Collapsed = false
	ref := record.EventReference{Session: a.opts.Session.ID, Sequence: 1}
	a.chat.output.AppendBlock(viewport.Block{Text: "summary", Summary: "summary", DetailRef: &ref})
	id := a.chat.output.Blocks[0].ID
	document, err := content.NewDocument(0, originalPageBytes, terminalOriginalBudget)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	if _, err := document.Write([]byte("late original")); err != nil {
		t.Fatal(err)
	}
	if err := document.Finish(); err != nil {
		t.Fatal(err)
	}
	_, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.chat.details = detailRead{cancel: cancel}
	a.page = "files"
	result := &detailResult{id: id, revision: a.chat.historyRevision, reference: ref,
		redaction: a.opts.Vault.RedactionVersion(), block: viewport.Block{Text: "late original"},
		document: &originalDocument{reference: ref, document: document}}
	a.receiveToolDetail(result)
	if a.chat.original != nil || document.Cached() || a.chat.output.Blocks[0].Details != "" {
		t.Fatal("hidden chat admitted or retained a late original")
	}
}
