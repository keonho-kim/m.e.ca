//go:build !tui && !server

// Purpose: Seed a saved conversation only for browser cases that exercise archive history.
// Pattern: Optional test fixture preparation.
// Usage: TestUIBrowserFixture opts in with MECA_UI_ARCHIVE=1.
// Related: cmd/meca/ui_browser_test.go, webui/e2e/fixture.ts.
package main

import (
	"fmt"
	"testing"

	"github.com/keonho-kim/meca/internal/agent/model"
	"github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
)

func uiArchive(t *testing.T, sessions *sqlite.Sessions, projectA string) string {
	t.Helper()
	archived, err := sessions.Create(t.Context(), projectA, projectA)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := archived.Close(); err != nil {
			t.Error(err)
		}
	}()
	archiveID := archived.Session().ID
	records := make([]record.Entry, 300)
	for index := range records {
		records[index] = record.Entry{Message: &model.Message{Role: "assistant", Content: fmt.Sprintf("Archive message %03d", index)}}
	}
	if err := archived.Commit(t.Context(), archiveID, records); err != nil {
		t.Fatal(err)
	}
	return archiveID
}
