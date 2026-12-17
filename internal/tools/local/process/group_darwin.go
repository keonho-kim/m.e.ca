// Purpose: Distinguish a Darwin group without live members from a denied signal.
// Pattern: Operating system adapter.
// Usage: stopGroup checks a failed signal on cancellation and after Wait.
// Related: internal/tools/local/process/run_unix.go.
package process

import (
	"syscall"

	"golang.org/x/sys/unix"
)

func groupGone(pid int, err error) bool {
	if err != syscall.EPERM {
		return err == syscall.ESRCH
	}
	// XNU killpg1 skips zombies. It can still find the group and return
	// EPERM when no signal targets remain. Check the whole group, not its leader.
	members, lookupErr := unix.SysctlKinfoProcSlice("kern.proc.pgrp", pid)
	if lookupErr != nil {
		return false
	}
	const zombie = 5 // Darwin sys/proc.h: SZOMB
	for i := range members {
		if members[i].Proc.P_stat != zombie {
			return false
		}
	}
	return true
}
