// Purpose: Verify language selection updates visible UI and persisted preferences while preserving conversation literals.
// Pattern: Virtual terminal settings tests.
// Usage: go test ./internal/tui/session -run TestLanguage.
// Related: internal/tui/session/language.go, internal/tui/session/history_load.go, internal/config/language.go.
package session

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"

	modelapi "github.com/keonho-kim/meca/internal/agent/model"
	runrecord "github.com/keonho-kim/meca/internal/agent/record"
	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/tui/locale"
	"github.com/keonho-kim/meca/internal/tui/viewport"
)

func TestLanguageMenuAppliesAndPersists(t *testing.T) {
	for _, tc := range []struct {
		preference           config.Language
		language             locale.Language
		header, measurements string
	}{
		{config.LanguageEnglish, locale.English, "STATUS IDLE", "Worked for 00:00:01 | INPUT 2 | OUTPUT 1 | TPS 1.0"},
		{config.LanguageFrench, locale.French, "ÉTAT INACTIF", "Durée 00:00:01 | ENTRÉE 2 | SORTIE 1 | JETONS/S 1,0"},
	} {
		t.Run(string(tc.preference), func(t *testing.T) {
			a := fixture(t)
			id := a.opts.Session.ID
			for _, message := range []modelapi.Message{{Role: "user", Content: "Keep 한글 INPUT literal"}, {Role: "assistant", Content: "Original 한국어 answer"}} {
				if err := a.opts.Store.Commit(a.ctx, id, []runrecord.Entry{{Message: &message}}); err != nil {
					t.Fatal(err)
				}
			}
			cp := runrecord.Checkpoint{ID: "run_language", Objective: "test", Status: runrecord.Answered, Phase: "finished", InstructionsDigest: strings.Repeat("a", 64)}
			stats := runrecord.Statistics{ElapsedMillis: 1000, GenerationMillis: 1000, Usage: &modelapi.TokenUsage{Input: 2, Output: 1}}
			if err := a.opts.Store.RecordEvent(a.ctx, id, runrecord.Event{Kind: "run_checkpoint", RunID: cp.ID, Checkpoint: &cp, Statistics: &stats}); err != nil {
				t.Fatal(err)
			}
			before, err := a.opts.Store.ContextMessages(a.ctx, id, 0, 16*1024*1024, true, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := a.loadHistory(); err != nil {
				t.Fatal(err)
			}
			a.chat.output.Collapsed = true
			typeInput(a, "!language")
			a.keyEvent(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			a.render()
			if a.page != "language" || !strings.Contains(screenLine(a.screen, 2, 80), "시스템 기본값") || keymapLabels(t, a)["Enter"] != "저장 확인" {
				t.Fatal("language menu or keymap missing")
			}
			a.compose.editor.Set("preserved draft")
			for languageChoices[a.choice].Value != tc.preference {
				a.keyEvent(tcell.NewEventKey(tcell.KeyRight, "", 0))
			}
			a.keyEvent(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			a.keyEvent(tcell.NewEventKey(tcell.KeyRune, "y", 0))
			a.receive(<-a.events)
			if a.page != "chat" || a.language != tc.language || a.opts.Config.Language != tc.preference || a.compose.editor.String() != "preserved draft" || !a.chat.output.Collapsed {
				t.Fatal("language did not apply without changing unrelated state")
			}
			a.render()
			if !strings.HasPrefix(screenLine(a.screen, 0, 80), tc.header) || !strings.Contains(a.chat.output.Blocks[0].Text, "\n\nAgent") || !strings.Contains(a.chat.output.Blocks[2].Text, tc.measurements) {
				t.Fatal("existing transcript labels were not refreshed")
			}
			after, err := a.opts.Store.ContextMessages(a.ctx, id, 0, 16*1024*1024, true, nil)
			if err != nil || !reflect.DeepEqual(before, after) || !strings.Contains(a.chat.output.Blocks[0].Text, before[0].Content) || !strings.Contains(a.chat.output.Blocks[1].Text, before[1].Content) {
				t.Fatal("language change modified conversation literals")
			}
			saved, err := config.Load(a.opts.State)
			if err != nil || saved.Language != tc.preference {
				t.Fatalf("saved language=%v err=%v", saved.Language, err)
			}
			a.openLanguage()
			if languageChoices[a.choice].Value != tc.preference {
				t.Fatal("current preference was not selected")
			}
		})
	}
}

func TestLanguageMenuPreservesPreferenceOnCancel(t *testing.T) {
	a := fixture(t)
	a.opts.Config.Language = config.LanguageFrench
	a.language = locale.French
	a.openLanguage()
	if languageChoices[a.choice].Value != config.LanguageFrench {
		t.Fatal("saved French preference was not selected")
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if a.opts.Config.Language != config.LanguageFrench || a.page != "chat" {
		t.Fatal("cancelling the menu changed the saved web preference")
	}
}

func TestLanguageSessionStartup(t *testing.T) {
	for _, test := range []struct {
		preference config.Language
		host, want string
	}{{config.LanguageKorean, "C", "상태 대기"}, {config.LanguageEnglish, "ko_KR.UTF-8", "STATUS IDLE"}} {
		t.Run(string(test.preference), func(t *testing.T) {
			t.Setenv("LC_ALL", test.host)
			a := fixture(t)
			a.opts.Config.Language = test.preference
			ctx, cancel := context.WithTimeout(a.ctx, 3*time.Second)
			done := make(chan struct{})
			go func() {
				defer close(done)
				for _, event := range []*tcell.EventKey{tcell.NewEventKey(tcell.KeyRune, "!quit", 0), tcell.NewEventKey(tcell.KeyEnter, "", 0)} {
					select {
					case a.screen.EventQ() <- event:
					case <-ctx.Done():
						return
					}
				}
			}()
			_, err := Run(ctx, a.screen, a.opts)
			cancel()
			<-done
			if err != nil || !strings.HasPrefix(screenLine(a.screen, 0, 80), test.want) {
				t.Fatalf("session language not applied: %q, %v", screenLine(a.screen, 0, 80), err)
			}
		})
	}
}

func TestLanguageFailureAndCancelPreserveSelection(t *testing.T) {
	a := fixture(t)
	a.language = locale.English
	a.chat.output.Append("preserved output", false)
	a.opts.UpdateConfig = func(context.Context, func(*config.Config)) (config.Config, error) {
		return config.Config{}, errors.New("config write failed")
	}
	a.openLanguage()
	a.keyEvent(tcell.NewEventKey(tcell.KeyRight, "", 0))
	a.keyEvent(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	a.keyEvent(tcell.NewEventKey(tcell.KeyRune, "y", 0))
	a.receive(<-a.events)
	if a.page != "language" || a.language != locale.English || a.opts.Config.Language != config.LanguageAuto || !strings.Contains(a.status, "config write failed") || a.chat.output.Blocks[0].Text != "preserved output" {
		t.Fatal("failed save changed the active language or history")
	}
	a.keyEvent(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if a.page != "chat" || a.language != locale.English || a.opts.Config.Language != config.LanguageAuto {
		t.Fatal("cancelling language selection changed its value")
	}
}

func TestLanguageReloadDiscardsOldHistoryResults(t *testing.T) {
	a := fixture(t)
	a.chat.historyRevision = 3
	a.chat.historyLoading = true
	a.receiveHistory(&historyPage{revision: 2, blocks: []viewport.Block{{Text: "old language"}}})
	if len(a.chat.output.Blocks) != 0 || !a.chat.historyLoading {
		t.Fatal("stale history replaced the refreshed language or current loading state")
	}
	a.receiveHistory(&historyPage{revision: 3, cursor: 1, blocks: []viewport.Block{{Text: "current language"}}})
	if a.chat.historyLoading || len(a.chat.output.Blocks) != 1 || a.chat.output.Blocks[0].Text != "current language" {
		t.Fatal("current history result was discarded")
	}
}
