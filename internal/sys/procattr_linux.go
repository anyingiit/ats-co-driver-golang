//go:build linux

package sys

import "syscall"

// setPdeathsig asks the kernel to deliver SIGTERM to the child when the process
// that created it (the supervisor) dies — including an uncatchable kill -9 or a
// crash. Linux-only: PR_SET_PDEATHSIG has no portable equivalent elsewhere, so
// the stdin lifeline and the Windows kill-on-close job are the backstops there.
func setPdeathsig(attr *syscall.SysProcAttr) {
	attr.Pdeathsig = syscall.SIGTERM
}
