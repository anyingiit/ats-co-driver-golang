//go:build windows

package sys

import (
	"context"
	"os/exec"
	"strings"
)

// LookupString reads a registry string value through reg.exe (W1 skeleton;
// W2 can replace with golang.org/x/sys/windows/registry per ADR-024).
func (s *System) LookupString(root, path, value string) (string, bool, error) {
	key := root + "\\" + path
	res := execRunner{}.Run(context.Background(), Spec{Name: "reg", Args: []string{"query", key, "/v", value}})
	if res.Err != nil || res.ExitCode != 0 {
		return "", false, res.Err
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 3 && strings.EqualFold(fields[0], value) {
			return strings.Join(fields[2:], " "), true, nil
		}
	}
	return "", false, nil
}

func (s *System) registryLookupString(root, path, value string) (string, bool) {
	v, ok, _ := s.LookupString(root, path, value)
	return v, ok
}

var _ = exec.Command
