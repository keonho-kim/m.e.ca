// Purpose: Classify a missing process group after a Linux signal.
// Pattern: Operating system adapter.
// Usage: stopGroup checks a failed signal on cancellation and after Wait.
// Related: internal/tools/local/process/run_unix.go.
package process

import "syscall"

func groupGone(_ int, err error) bool {
	return err == syscall.ESRCH
}
