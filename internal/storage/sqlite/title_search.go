// Purpose: Search a picker-owned title snapshot with substring semantics for any language.
// Pattern: Lazy, in-memory SQLite FTS5 projection.
// Usage: The startup picker shares this index across edits and closes it on selection.
// Related: internal/tui/startup/resume.go, internal/storage/sqlite/conversations.go.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	session "github.com/keonho-kim/meca/internal/storage/session"
)

type TitleSearch struct {
	Items []session.Conversation
	db    *sql.DB
}

func (t *TitleSearch) Close() error {
	if t.db == nil {
		return nil
	}
	db := t.db
	t.db = nil
	return db.Close()
}

func titleText(c session.Conversation) string {
	return strings.ToLower(c.Summary + "\n" + c.DisplayRoot + "\n" + c.ID)
}

func (t *TitleSearch) build(ctx context.Context) error {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	defer func() {
		if t.db == nil {
			db.Close()
		}
	}()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE VIRTUAL TABLE titles USING fts5(label, tokenize='trigram case_sensitive 1',content='')`); err != nil {
		return err
	}
	insert, err := tx.PrepareContext(ctx, "INSERT INTO titles(rowid,label) VALUES(?,?)")
	if err != nil {
		return err
	}
	defer insert.Close()
	for i, c := range t.Items {
		if _, err := insert.ExecContext(ctx, i+1, titleText(c)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	t.db = db
	return nil
}

func (t *TitleSearch) Find(ctx context.Context, query string) ([]session.Conversation, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return t.Items, nil
	}
	var hits []session.Conversation
	// A trigram index cannot represent shorter queries. Avoid building one for small lists.
	if utf8.RuneCountInString(query) < 3 || len(t.Items) < 64 || len(t.Items) > 4096 {
		for _, c := range t.Items {
			if strings.Contains(titleText(c), query) {
				hits = append(hits, c)
			}
		}
		return hits, ctx.Err()
	}
	if t.db == nil {
		if err := t.build(ctx); err != nil {
			return nil, err
		}
	}
	phrase := `"` + strings.ReplaceAll(query, `"`, `""`) + `"`
	rows, err := t.db.QueryContext(ctx, "SELECT rowid FROM titles WHERE titles MATCH ? ORDER BY rowid", phrase)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		hits = append(hits, t.Items[n-1])
	}
	return hits, rows.Err()
}

// SaveTitle takes the same writer lease as execution, so a busy session cannot be edited.
func (s *Sessions) SaveTitle(ctx context.Context, value session.Conversation) (err error) {
	if strings.TrimSpace(value.Summary) == "" || strings.IndexFunc(value.Summary, unicode.IsControl) >= 0 || utf8.RuneCountInString(value.Summary) > 80 {
		return fault.Errorf(diag.SqliteInvalidSessionSummary)
	}
	store, err := s.Open(ctx, value.ProjectRoot, value.ID)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	lease, err := store.LeaseSession()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lease.Close()) }()
	_, err = store.execWrite(ctx, "UPDATE session_options SET pinned=?,title=? WHERE singleton=1", value.Pinned, value.Summary)
	return err
}
