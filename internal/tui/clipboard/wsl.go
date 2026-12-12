// Purpose: Read the Windows host clipboard from a local WSL session without Linux clipboard tools.
// Pattern: Windows PowerShell binary-pipe adapter.
// Usage: WSL detection precedes Wayland/X11 selection; no resident bridge is started.
// Related: internal/host/wsl/discovery.go, internal/tui/clipboard/process.go.
package clipboard

import (
	"context"
	"errors"
	"os/exec"

	diag "github.com/keonho-kim/meca/internal/diagnostics/catalog"
	faults "github.com/keonho-kim/meca/internal/diagnostics/fault"
	"github.com/keonho-kim/meca/internal/host/wsl"
	native "golang.design/x/clipboard"
)

// The Windows Job Object bounds conversion memory in that process.
// readProcess reserves only the framed bytes received by MECA.
func readWSL(ctx context.Context) (native.Image, error) {
	path, err := wsl.PowerShell()
	if err != nil {
		return native.Image{}, faults.New(diag.Unavailable, diag.ClipboardImageWSLUnavailable)
	}
	cmd := exec.CommandContext(ctx, path, "-NoProfile", "-NonInteractive", "-STA", "-Command", windowsImageScript())
	value, err := readProcess(ctx, cmd)
	var failure *faults.Error
	if errors.As(err, &failure) {
		return value, err
	}
	if err != nil && !errors.Is(err, native.ErrNoData) && !errors.Is(err, native.ErrImageLimit) && ctx.Err() == nil {
		return value, faults.New(diag.Unavailable, diag.ClipboardImageWSLUnavailable)
	}
	return value, err
}
