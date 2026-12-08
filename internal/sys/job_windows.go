//go:build windows

package sys

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// newPlatformKillOnCloseJob creates the Windows job object with
// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE and returns the shared implementation with
// the real kernel32 hooks.
func newPlatformKillOnCloseJob() (KillOnCloseJob, error) {
	return newKillOnCloseJob(windowsJobHooks())
}

// windowsJobHooks are the kernel32 primitives behind the job object.
func windowsJobHooks() jobHooks {
	return jobHooks{
		create: func() (any, error) {
			h, err := windows.CreateJobObject(nil, nil)
			if err != nil {
				return nil, err
			}
			info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
			info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
			if _, err := windows.SetInformationJobObject(
				h,
				windows.JobObjectExtendedLimitInformation,
				uintptr(unsafe.Pointer(&info)),
				uint32(unsafe.Sizeof(info)),
			); err != nil {
				_ = windows.CloseHandle(h)
				return nil, err
			}
			return h, nil
		},
		assign: func(job any, pid int) error {
			proc, err := windows.OpenProcess(
				windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
			if err != nil {
				return err
			}
			defer func() { _ = windows.CloseHandle(proc) }()
			return windows.AssignProcessToJobObject(job.(windows.Handle), proc)
		},
		close: func(job any) error { return windows.CloseHandle(job.(windows.Handle)) },
	}
}
