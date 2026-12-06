// Purpose: Verify host calls and connection shutdown leave no background goroutines.
// Pattern: Package lifecycle test boundary.
// Usage: go test -race ./internal/host.
// Related: internal/host/lifecycle_test.go, internal/host/registry.go.
package host

import (
	"testing"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }
