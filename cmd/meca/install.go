// Purpose: Dispatch installation, upgrade and removal before build-selected completion presentation.
// Pattern: Composition Root.
// Usage: start dispatches maintenance before conversation bootstrap or terminal setup.
// Related: cmd/meca/main.go, cmd/meca/upgrade.go, internal/commands/install/install.go.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/keonho-kim/meca/internal/commands/install"
	"github.com/keonho-kim/meca/internal/commands/startup"
	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	"github.com/keonho-kim/meca/internal/storage/sqlite"
	"github.com/keonho-kim/meca/internal/tools/browser"
)

func maintenance(ctx context.Context, mode startup.Mode, home string) error {
	if mode.Action == startup.Upgrade {
		return upgradeCurrent(ctx, home, mode.UpgradeKind)
	}
	if mode.Action == startup.Uninstall {
		if err := install.Uninstall(ctx, home); err != nil {
			return err
		}
		fmt.Fprintln(os.Stdout, "MECA 삭제 완료: 설치 실행 파일, PATH 등록, 저장 데이터와 인증정보를 정리했습니다.")
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	options := install.Options{Home: home, Executable: executable, Shell: os.Getenv("SHELL"), Path: os.Getenv("PATH")}
	if mode.MigrateSessions {
		options.MigrateState = func(ctx context.Context, state string) error {
			_, err := sqlite.MigrateSessions(ctx, filepath.Join(state, "sessions"))
			return err
		}
	}
	var extensionMessage string
	if mode.BrowserExtension {
		if err := startup.CheckAgentUser(os.Geteuid()); err != nil {
			return err
		}
		options.PrepareExtension = func(ctx context.Context, state string) error {
			fmt.Fprintln(os.Stderr, diag.Text(diag.BrowserInstallPreparing))
			paths, err := browser.PrepareAndCheck(ctx, state)
			if err == nil {
				extensionMessage = diag.Text(diag.BrowserInstallReady, paths.Agent, paths.Browser)
			}
			return err
		}
	}
	result, err := install.Install(ctx, options)
	if result.Binary != "" {
		fmt.Fprintln(os.Stdout, "MECA 설치 완료:", result.Binary)
	}
	if err != nil {
		return err
	}
	if extensionMessage != "" {
		if _, err := fmt.Fprintln(os.Stdout, extensionMessage); err != nil {
			return err
		}
	}
	return announceInstallation(ctx, mode, result)
}
