//go:build server && !tui

// Purpose: Dispatch the API-only executable without terminal adapters.
// Pattern: Build-selected composition root.
// Usage: start passes a server mode already checked by startup.
// Related: cmd/meca/main.go, cmd/meca/server.go.
package main

import (
	"context"

	"github.com/keonho-kim/meca/internal/commands/startup"
	"github.com/keonho-kim/meca/internal/config"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
	"github.com/keonho-kim/meca/internal/tools/browser/webfetch"
)

func runClipboardWorker([]string) (bool, int) { return false, 0 }

func runMode(ctx context.Context, mode startup.Mode, cfg config.Config, home, state string, sessions *sqlite.Sessions, web *webfetch.Client) error {
	return runServer(ctx, mode, cfg, home, state, sessions, web)
}
