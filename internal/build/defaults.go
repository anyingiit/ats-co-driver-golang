package build

// DefaultBuildConstants returns the build-time constants used by the Go
// pipeline (interface policy equivalent of build.ts#defaultBuildConstants).
func DefaultBuildConstants() map[string]string {
	return map[string]string{
		"module":   "ats-co-driver",
		"binary":   "ats-co-driver",
		"platform": "darwin,linux,windows",
	}
}
