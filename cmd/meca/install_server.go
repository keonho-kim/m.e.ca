//go:build server && !tui

// Purpose: Report API-only installation without launching an interactive shell.
// Pattern: Process presentation adapter.
// Usage: maintenance calls this after installation resources close.
// Related: cmd/meca/install.go, internal/commands/install/install.go.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/keonho-kim/meca/internal/commands/install"
	"github.com/keonho-kim/meca/internal/commands/startup"
)

func announceInstallation(_ context.Context, _ startup.Mode, result install.Installed) error {
	_, err := fmt.Fprintf(os.Stdout, "API 서버 시작: %s [path] --server\n", result.Binary)
	return err
}
