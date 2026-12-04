package ci

import (
	"context"
	"os"
	"strings"
	"testing"
)

// TestEffectiveBlockCoverageClampToZero covers the negative clamp.
func TestEffectiveBlockCoverageClampToZero(t *testing.T) {
	per := map[string]*coverageFileStat{
		"a": {ExemptBlocks: 5, BlocksCovered: 2},
	}
	if got := effectiveBlockCoverage(1, per); got != 0 {
		t.Fatalf("clamp = %d", got)
	}
}

// TestRealProcessWaitTwice covers the non-ExitError Wait arm.
func TestRealProcessWaitTwice(t *testing.T) {
	r := RealRunner{}
	proc, err := r.Start(context.Background(), "true", nil, "", nil, nil, nil)
	if err != nil {
		t.Skip("true unavailable")
	}
	if _, err := proc.Wait(); err != nil {
		t.Fatalf("first wait: %v", err)
	}
	code, err := proc.Wait()
	if err == nil {
		t.Fatal("second wait should error")
	}
	if code != -1 {
		t.Fatalf("code = %d", code)
	}
}

// TestBuildLinuxTarDebStepFail covers the deb sub-step failure return.
func TestBuildLinuxTarDebStepFail(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go build -trimpath") {
			return Result{ExitCode: 0}
		}
		return Result{ExitCode: 0}
	}
	// The deb step needs the built package tree; strip it so IsDir fails.
	d.FS = &noDirFS{mem: fs}
	if code := buildLinuxTar(NewCmd(d), "/repo/bin", "1.0.0"); code != ExitFail {
		t.Fatal("deb step failure")
	}
}

// noDirFS delegates to the memFS but hides the built package tree, forcing the
// deb sub-step of buildLinuxTar to fail.
type noDirFS struct {
	mem *memFS
}

func (f *noDirFS) ReadFile(p string) ([]byte, error)                 { return f.mem.ReadFile(p) }
func (f *noDirFS) WriteFile(p string, b []byte, m os.FileMode) error { return f.mem.WriteFile(p, b, m) }
func (f *noDirFS) MkdirAll(p string, m os.FileMode) error            { return f.mem.MkdirAll(p, m) }
func (f *noDirFS) RemoveAll(p string) error                          { return f.mem.RemoveAll(p) }
func (f *noDirFS) Remove(p string) error                             { return f.mem.Remove(p) }
func (f *noDirFS) Rename(a, b string) error                          { return f.mem.Rename(a, b) }
func (f *noDirFS) ReadDir(p string) ([]os.DirEntry, error)           { return f.mem.ReadDir(p) }
func (f *noDirFS) Chmod(p string, m os.FileMode) error               { return f.mem.Chmod(p, m) }
func (f *noDirFS) Symlink(a, b string) error                         { return f.mem.Symlink(a, b) }
func (f *noDirFS) Stat(p string) (os.FileInfo, error) {
	if strings.HasSuffix(p, "ats-co-driver-linux-amd64") {
		return nil, os.ErrNotExist
	}
	return f.mem.Stat(p)
}
