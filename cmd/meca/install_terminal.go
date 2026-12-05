//go:build !server

// Purpose: Present terminal installation and optionally activate its login shell.
// Pattern: Process presentation adapter.
// Usage: maintenance calls this after installation resources close.
// Related: cmd/meca/install.go, cmd/meca/install_shell.go.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/keonho-kim/meca/internal/commands/install"
	"github.com/keonho-kim/meca/internal/commands/startup"
	"golang.org/x/term"
)

func announceInstallation(ctx context.Context, mode startup.Mode, result install.Installed) error {
	if result.RestartShell {
		if !mode.NoShell && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) {
			fmt.Fprintln(os.Stdout, "PATH 적용을 위해 로그인 셸을 시작합니다.")
			return activateInstallShell(ctx, os.Getenv("SHELL"), result.Binary)
		}
		fmt.Fprintln(os.Stdout, "새 터미널에서 meca를 실행하세요. 현재 터미널에 반영: exec \"$SHELL\" -l")
	} else {
		fmt.Fprintln(os.Stdout, "meca 명령으로 시작하세요.")
	}
	return nil
}
