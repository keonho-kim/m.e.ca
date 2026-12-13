// Purpose: Parse scoped search arguments and display matching installed reference sections.
// Pattern: CLI adapter with a shared installation lease.
// Usage: cmd/meca dispatches develop before conversation initialization.
// Related: internal/commands/startup/parse.go, internal/skills/search/search.go, internal/config/statefs/lease_unix.go.
package develop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/keonho-kim/meca/internal/commands/install"
	"github.com/keonho-kim/meca/internal/config/statefs"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/skills/search"
)

func Run(ctx context.Context, home string, args []string, stdout io.Writer) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	scope := ""
	if len(args) >= 2 && args[0] == "--skill" {
		scope = strings.TrimPrefix(args[1], "meca:")
		if !search.Supports(scope) {
			return fault.Errorf(diag.DevelopUsage)
		}
		args = args[2:]
	}
	query := strings.TrimSpace(strings.Join(args, " "))
	if query == "" || strings.HasPrefix(query, "-") {
		return fault.Errorf(diag.DevelopUsage)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	lease, err := statefs.Lease(root, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lease.Close()) }()
	if err := install.CheckReady(home); err != nil {
		return err
	}
	matches, err := search.Find(ctx, home, scope, query)
	if errors.Is(err, os.ErrNotExist) {
		return fault.Errorf(diag.DevelopSearchUnavailable, filepath.Join(home, ".meca/skills"), err)
	}
	if err != nil {
		return fault.Errorf(diag.DevelopSearchFailed, err)
	}
	if len(matches) == 0 {
		_, err = fmt.Fprintln(stdout, "No matching reference. Try shorter keywords.")
		return err
	}
	for _, m := range matches {
		if err := ctx.Err(); err != nil {
			return err
		}
		suffix := ""
		if m.Excerpt != "" {
			suffix = " — " + m.Excerpt
		}
		if _, err := fmt.Fprintf(stdout, "meca:%s %s:%d: %s [%d/%d terms]%s\n", m.Skill, m.Path, m.Line, m.Heading, m.Terms, m.Total, suffix); err != nil {
			return err
		}
	}
	return ctx.Err()
}
