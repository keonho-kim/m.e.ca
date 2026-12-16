// Purpose: Persist private child identity, completion status and usage in the parent journal.
// Pattern: SQLite resource owner.
// Usage: The command composition root opens isolated workers and records their final usage.
// Related: internal/storage/sqlite/schema.go, cmd/meca/team.go, internal/storage/sqlite/usage.go.
package sqlite

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"

	"github.com/keonho-kim/meca/internal/agent/model"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
)

// Keep the published 29.swarm checksum stable.
const swarmTable = `
CREATE TABLE IF NOT EXISTS session_options(
 singleton INTEGER PRIMARY KEY CHECK(singleton=1), swarm INTEGER NOT NULL DEFAULT 0,
 title TEXT NOT NULL DEFAULT '', pinned INTEGER NOT NULL DEFAULT 0
);
INSERT OR IGNORE INTO session_options(singleton) VALUES(1);
` + jobsTable

const jobsTable = `CREATE TABLE IF NOT EXISTS swarm_jobs(
 child TEXT PRIMARY KEY, generation TEXT NOT NULL, mode TEXT NOT NULL, objective TEXT NOT NULL,
 started TEXT NOT NULL, status TEXT NOT NULL, input INTEGER NOT NULL DEFAULT 0,
 output INTEGER NOT NULL DEFAULT 0,cost REAL, cache_read INTEGER NOT NULL DEFAULT 0,cache_write INTEGER NOT NULL DEFAULT 0
) WITHOUT ROWID;
`

func (s *Store) OpenSwarmChild(ctx context.Context, id, mode string) (*Store, *SessionLease, string, error) {
	catalog, err := s.teamSessions()
	if err != nil {
		return nil, nil, "", err
	}
	var child *Store
	if id == "" {
		child, err = catalog.Create(ctx, s.session.ProjectRoot, s.session.DisplayRoot)
	} else {
		var existing string
		if !sessionstate.ValidID(id) {
			return nil, nil, "", fault.Errorf(diag.SwarmStale)
		}
		err = s.db.QueryRowContext(ctx, "SELECT mode FROM swarm_jobs WHERE child=?", id).Scan(&existing)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, nil, "", err
		}
		if err != nil || existing != mode {
			return nil, nil, "", fault.Errorf(diag.SwarmStale)
		}
		child, err = catalog.Open(ctx, s.session.ProjectRoot, id)
	}
	if err != nil {
		return nil, nil, "", err
	}
	lease, err := child.LeaseSession()
	if err != nil {
		return nil, nil, "", errors.Join(err, child.Close())
	}
	// Keep old audit fields intact on resume. New requests store their
	// objective only in the child journal.
	gen := rand.Text()
	_, err = s.execWrite(ctx, `INSERT INTO swarm_jobs(child,generation,mode,objective,started,status) VALUES(?,?,?,'','','running')
 ON CONFLICT(child) DO UPDATE SET generation=excluded.generation,status='running'`, child.session.ID, gen, mode)
	if err != nil {
		return nil, nil, "", errors.Join(err, child.Close(), lease.Close())
	}
	return child, lease, gen, nil
}

func (s *Store) FinishSwarmChild(ctx context.Context, id, generation, status string, u model.TokenUsage) error {
	result, err := s.execWrite(ctx, "UPDATE swarm_jobs SET status=?,input=?,output=?,cost=?,cache_read=?,cache_write=? WHERE child=? AND generation=? AND status='running'", status, u.Input, u.Output, u.Cost, u.CacheRead, u.CacheWrite, id, generation)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if n != 1 {
		return errors.Join(err, fault.Errorf(diag.SwarmStale))
	}
	return err
}

func (s *Store) withChildUsage(ctx context.Context, own model.TokenUsage) (model.TokenUsage, error) {
	var u model.TokenUsage
	var cost sql.NullFloat64
	err := s.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(input),0),COALESCE(SUM(output),0),SUM(cost),COALESCE(SUM(cache_read),0),COALESCE(SUM(cache_write),0) FROM swarm_jobs").Scan(&u.Input, &u.Output, &cost, &u.CacheRead, &u.CacheWrite)
	if err != nil {
		return model.TokenUsage{}, err
	}
	if cost.Valid {
		u.Cost = &cost.Float64
	}
	total := own.Add(u)
	return total, total.CheckTotals()
}
