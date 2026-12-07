//go:build !linux

package sys

import "syscall"

// setPdeathsig is a no-op on non-Linux platforms: Linux's PR_SET_PDEATHSIG has
// no darwin equivalent, and the stdin lifeline (plus the Windows kill-on-close
// job object) already terminate children when the supervisor dies.
func setPdeathsig(attr *syscall.SysProcAttr) {
	_ = attr // no portable parent-death signal off Linux
}
