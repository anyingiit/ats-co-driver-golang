package sys

// Platform-neutral process-start helpers. The windows implementation behind the
// build tag delegates the flag computation here so the mapping
// HideWindow -> CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP is unit-tested on
// every host; only the CreateProcess syscall itself needs a Windows machine.

const (
	// winCreateNewProcessGroup mirrors windows.CREATE_NEW_PROCESS_GROUP: the
	// child gets its own console process group so the supervisor can deliver
	// CTRL_BREAK to it as a graceful stop (and CTRL_BREAK does not reach the
	// supervisor's own group).
	winCreateNewProcessGroup uint32 = 0x00000200
	// winCreateNoWindow mirrors windows.CREATE_NO_WINDOW: start a console
	// application without allocating a console window (no flash).
	winCreateNoWindow uint32 = 0x08000000
)

// windowsCreationFlags computes the CreateProcess creation flags for a child.
// The new-process-group flag is always set (graceful CTRL_BREAK target); the
// no-window flag is added when the child must start without flashing a console
// window.
func windowsCreationFlags(hide bool) uint32 {
	flags := winCreateNewProcessGroup
	if hide {
		flags |= winCreateNoWindow
	}
	return flags
}
