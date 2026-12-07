//go:build !windows

package sys

// newPlatformKillOnCloseJob returns the no-op job: POSIX has no job object, and
// the stdin lifeline plus the process group already terminate orphaned children.
func newPlatformKillOnCloseJob() (KillOnCloseJob, error) {
	return newNoopKillOnCloseJob(), nil
}
