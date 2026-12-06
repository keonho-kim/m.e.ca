// Purpose: Cancel opt-in native browser work on interruption so test cleanup can join owned processes.
// Pattern: Test-process signal context with test-scoped cancellation.
// Usage: Native browser tests call nativeTestContext; ordinary tests retain normal signal behavior.
// Related: internal/tools/browser/native_test.go, scripts/test/integration.py.
package browser

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"testing"
)

var nativeContext = context.Background()

func TestMain(m *testing.M) {
	if os.Getenv("MECA_BROWSER_NATIVE_AGENT") == "" && os.Getenv("MECA_TEST_NATIVE_WEBFETCH") != "1" {
		os.Exit(m.Run())
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	nativeContext = ctx
	code := m.Run()
	stop()
	os.Exit(code)
}

func nativeTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	stop := context.AfterFunc(nativeContext, cancel)
	t.Cleanup(func() { stop(); cancel() })
	return ctx
}
