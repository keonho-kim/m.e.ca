// Purpose: Retire only the verified, formerly bundled combined skill.
// Pattern: Filesystem synchronization boundary.
// Usage: Install refreshes owned files under its exclusive application-state lease.
// Related: internal/config/bootstrap/skills.go, internal/config/statefs/files.go, internal/commands/install/install.go.
package bootstrap

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"

	"github.com/keonho-kim/meca/internal/config/statefs"
	diagcatalog "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
)

// Only the shipped entrypoint identifies the combined bundle. A personal skill
// with the same name or a customized entrypoint must stay in place.
func archiveDevelopmentBundle(ctx context.Context, state, directory *os.Root) (err error) {
	const shipped = "97c998195be55e93475c073e258d97d01c2f159125e92818fa28bc5c4f49253f"
	info, err := directory.Lstat("development")
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return nil
	}
	old, err := directory.OpenRoot("development")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, old.Close()) }()
	entry, err := old.Lstat("SKILL.md")
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !entry.Mode().IsRegular() || entry.Size() > 8<<10 {
		return nil
	}
	file, err := old.Open("SKILL.md")
	if err != nil {
		return err
	}
	digest := sha256.New()
	_, readErr := io.Copy(digest, io.LimitReader(file, (8<<10)+1))
	if err := errors.Join(readErr, file.Close(), ctx.Err()); err != nil {
		return err
	}
	if hex.EncodeToString(digest.Sum(nil)) != shipped {
		return nil
	}
	current, err := state.Lstat("skills/development")
	if err != nil {
		return err
	}
	if !os.SameFile(info, current) {
		return faults.Errorf(diagcatalog.BootstrapChangedDuringInitialization, "skills/development")
	}
	// Preserve extra files and edited references outside the discovery roots.
	if err := state.Rename("skills/development", "retired-development-"+rand.Text()); err != nil {
		return err
	}
	return errors.Join(statefs.SyncDirectory(directory), statefs.SyncDirectory(state))
}
