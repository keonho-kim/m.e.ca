// Purpose: Visit only canonical public and private team session database paths.
// Pattern: Filesystem migration boundary.
// Usage: Upgrade scans twice without retaining an unbounded file list.
// Related: internal/storage/sqlite/migration_runner.go, internal/storage/sqlite/directories.go.
package sqlite

import (
	"context"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	sessionstate "github.com/keonho-kim/meca/internal/storage/session"
)

func walkMigrationDatabases(ctx context.Context, directory string, visit func(path, id string) error) error {
	info, err := os.Lstat(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fault.New(diag.FailedPrecondition, diag.SqliteMigrationTargetInvalid, directory)
	}
	return filepath.WalkDir(directory, func(path string, entry fs.DirEntry, readErr error) error {
		if readErr != nil {
			return readErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fault.New(diag.FailedPrecondition, diag.SqliteMigrationTargetInvalid, path)
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".db") || !strings.HasPrefix(entry.Name(), "session_") {
			return nil
		}
		id := strings.TrimSuffix(entry.Name(), ".db")
		if !sessionstate.ValidID(id) || !validMigrationLocation(directory, path) || !entry.Type().IsRegular() {
			return fault.New(diag.FailedPrecondition, diag.SqliteMigrationTargetInvalid, path)
		}
		return visit(path, id)
	})
}

func validMigrationLocation(directory, path string) bool {
	relative, err := filepath.Rel(directory, path)
	if err != nil {
		return false
	}
	parts := strings.Split(relative, string(filepath.Separator))
	if len(parts) != 2 && len(parts) != 5 && len(parts) != 8 {
		return false
	}
	group := parts[0]
	dash := strings.LastIndexByte(group, '-')
	if dash < 1 || len(group)-dash-1 != 32 {
		return false
	}
	if _, err := hex.DecodeString(group[dash+1:]); err != nil {
		return false
	}
	for i := 1; i < len(parts)-1; i += 3 {
		if parts[i] != ".team" || !sessionstate.ValidID(parts[i+1]) || parts[i+2] != group {
			return false
		}
	}
	return true
}
