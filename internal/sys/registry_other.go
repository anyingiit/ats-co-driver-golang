//go:build !windows

package sys

// LookupString is a Windows-only capability in W1; unix platforms return
// ErrUnsupported (callers must use their native location rules).
func (s *System) LookupString(string, string, string) (string, bool, error) {
	return "", false, ErrUnsupported
}

func (s *System) registryLookupString(string, string, string) (string, bool) { return "", false }
