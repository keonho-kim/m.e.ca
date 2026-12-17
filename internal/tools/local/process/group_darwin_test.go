// Purpose: Verify a denied signal remains an error while its macOS group has a live process.
// Pattern: Real group lifecycle with a deterministic signal error.
// Usage: go test ./internal/tools/local/process -run TestDarwinGroup
// Related: internal/tools/local/process/group_darwin.go, internal/tools/local/process/run_unix.go.
package process

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestDarwinGroupDenialBeforeAndAfterExit(t *testing.T) {
	// Keep the group alive until the test closes stdin. The kernel only
	// exposes the post-Wait EPERM intermittently under concurrent exits.
	cmd := exec.CommandContext(t.Context(), "/bin/cat")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	if groupGone(pid, syscall.EPERM) {
		t.Error("ignored a denied signal to a live process group")
	}
	if err := input.Close(); err != nil {
		t.Error(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if !groupGone(pid, syscall.EPERM) {
		t.Fatal("empty group would turn a successful command into a failure")
	}
}
