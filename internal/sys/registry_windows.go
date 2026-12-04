//go:build windows

package sys

import (
	"context"
	"os/exec"
)

// LookupString reads a registry string value through reg.exe (W1 skeleton;
// W2 can replace with golang.org/x/sys/windows/registry per ADR-024).
func (s *System) LookupString(root, path, value string) (string, bool, error) {
	key := root + "\\" + path
	res := execRunner{}.Run(context.Background(), Spec{Name: "reg", Args: []string{"query", key, "/v", value}})
	if res.Err != nil || res.ExitCode != 0 {
		return "", false, res.Err
	}
	v, ok := parseRegQueryOutput(res.Stdout, value)
	return v, ok, nil
}

func (s *System) registryLookupString(root, path, value string) (string, bool) {
	v, ok, _ := s.LookupString(root, path, value)
	return v, ok
}

var _ = exec.Command
