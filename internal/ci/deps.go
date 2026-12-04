// Package ci implements the repository's build/CI/gate scripts in Go.
//
// Every command is a port of a previously shell/Python script; the scripts are
// kept as thin wrappers that delegate here. External effects (processes, files,
// clock, environment, stdout/stderr) go through the Deps seams so the whole
// package can be exercised by unit tests without touching the host.
package ci

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// ToolVersion is the codriver-ci tool version.
const ToolVersion = "0.1.0-p6"

// Exit codes shared by the ported scripts.
const (
	ExitOK    = 0
	ExitFail  = 1
	ExitUsage = 2
)

// Result is one finished child process.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// Process is a started child process.
type Process interface {
	Signal(os.Signal) error
	Wait() (int, error)
	// Exited reports whether the child has already terminated.
	Exited() bool
}

// Runner runs child processes.
type Runner interface {
	// Run executes name with args in dir and returns captured output.
	Run(ctx context.Context, name string, args []string, dir string, env []string) Result
	// Start launches a long-lived child (smoke tests).
	Start(ctx context.Context, name string, args []string, dir string, env []string, stdout, stderr io.Writer) (Process, error)
	// LookPath reports the path of an executable on PATH.
	LookPath(name string) (string, error)
}

// FileSystem is the file-operation port.
type FileSystem interface {
	ReadFile(string) ([]byte, error)
	WriteFile(string, []byte, os.FileMode) error
	MkdirAll(string, os.FileMode) error
	RemoveAll(string) error
	Remove(string) error
	Rename(string, string) error
	Stat(string) (os.FileInfo, error)
	ReadDir(string) ([]os.DirEntry, error)
	Chmod(string, os.FileMode) error
	Symlink(string, string) error
}

// HTTPGet performs one GET request; used by smoke/package verification.
type HTTPGet func(url string, timeout time.Duration) (status int, body []byte, err error)

// Listen is the loopback bind probe used by smoke to check port release.
type Listen func(network, addr string) (net.Listener, error)

// Deps carries every host interaction a command may perform.
type Deps struct {
	Stdout  io.Writer
	Stderr  io.Writer
	FS      FileSystem
	Runner  Runner
	Env     func(string) string
	Now     func() time.Time
	Sleep   func(time.Duration)
	HTTPGet HTTPGet
	Listen  Listen
	// Rand fills n random bytes (crypto/rand in production, injectable in tests).
	Rand func([]byte) error
	// Getwd reports the process working directory (injectable in tests).
	Getwd   func() (string, error)
	GOOS    string
	GOARCH  string
	TempDir func(dir, pattern string) (string, error)
	Root    string
	Self    string
}

// DefaultDeps returns the production wiring for the current host.
// defaultDepsGetwd is the injectable working-directory probe used by DefaultDeps.
var defaultDepsGetwd = os.Getwd

func DefaultDeps() *Deps {
	root, err := defaultDepsGetwd()
	if err != nil {
		root = "."
	}
	self := ""
	if len(os.Args) > 0 {
		self = os.Args[0]
	}
	return &Deps{
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		FS:      RealFS{},
		Runner:  RealRunner{},
		Env:     os.Getenv,
		Now:     time.Now,
		Sleep:   time.Sleep,
		HTTPGet: realHTTPGet,
		Listen:  net.Listen,
		GOOS:    runtime.GOOS,
		GOARCH:  runtime.GOARCH,
		TempDir: os.MkdirTemp,
		Root:    root,
		Self:    self,
	}
}

// RealFS is the production FileSystem.
type RealFS struct{}

// ReadFile implements FileSystem.
func (RealFS) ReadFile(p string) ([]byte, error) { return os.ReadFile(p) }

// WriteFile implements FileSystem.
func (RealFS) WriteFile(p string, b []byte, m os.FileMode) error { return os.WriteFile(p, b, m) }

// MkdirAll implements FileSystem.
func (RealFS) MkdirAll(p string, m os.FileMode) error { return os.MkdirAll(p, m) }

// RemoveAll implements FileSystem.
func (RealFS) RemoveAll(p string) error { return os.RemoveAll(p) }

// Remove implements FileSystem.
func (RealFS) Remove(p string) error { return os.Remove(p) }

// Rename implements FileSystem.
func (RealFS) Rename(a, b string) error { return os.Rename(a, b) }

// Stat implements FileSystem.
func (RealFS) Stat(p string) (os.FileInfo, error) { return os.Stat(p) }

// ReadDir implements FileSystem.
func (RealFS) ReadDir(p string) ([]os.DirEntry, error) { return os.ReadDir(p) }

// Chmod implements FileSystem.
func (RealFS) Chmod(p string, m os.FileMode) error { return os.Chmod(p, m) }

// Symlink implements FileSystem.
func (RealFS) Symlink(a, b string) error { return os.Symlink(a, b) }

// RealRunner is the production Runner.
type RealRunner struct{}

// Run implements Runner.
func (RealRunner) Run(ctx context.Context, name string, args []string, dir string, env []string) Result {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	res := Result{Stdout: out.String(), Stderr: errb.String()}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = -1
			res.Err = err
		}
	}
	return res
}

// Start implements Runner.
func (RealRunner) Start(ctx context.Context, name string, args []string, dir string, env []string, stdout, stderr io.Writer) (Process, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &realProcess{cmd: cmd}, nil
}

// LookPath implements Runner.
func (RealRunner) LookPath(name string) (string, error) { return exec.LookPath(name) }

type realProcess struct {
	cmd    *exec.Cmd
	exited bool
}

func (p *realProcess) Signal(sig os.Signal) error {
	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Signal(sig)
}

func (p *realProcess) Wait() (int, error) {
	err := p.cmd.Wait()
	p.exited = true
	if err == nil {
		return 0, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	return -1, err
}

func realHTTPGet(url string, timeout time.Duration) (int, []byte, error) {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

// Cmd is a command execution context with a sticky error: the first failure is
// recorded (and reported) and later effects become no-ops, mirroring a shell
// script that aborted, while still letting the Go code run to its return.
type Cmd struct {
	*Deps
	err error
}

// NewCmd wraps deps for one command invocation. Optional seams are filled with
// their production implementations so a partial Deps literal still works.
func NewCmd(d *Deps) *Cmd {
	if d.Rand == nil {
		d.Rand = func(b []byte) error { _, err := rand.Read(b); return err }
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Sleep == nil {
		d.Sleep = time.Sleep
	}
	if d.Env == nil {
		d.Env = os.Getenv
	}
	if d.FS == nil {
		d.FS = RealFS{}
	}
	if d.Runner == nil {
		d.Runner = RealRunner{}
	}
	return &Cmd{Deps: d}
}

// Err returns the first recorded error.
func (c *Cmd) Err() error { return c.err }

// Failed reports whether an error was recorded.
func (c *Cmd) Failed() bool { return c.err != nil }

// Failf records the first error and reports it on stderr.
func (c *Cmd) Failf(format string, args ...any) { c.fail(fmt.Errorf(format, args...)) }

func (c *Cmd) fail(err error) {
	if c.err != nil {
		return
	}
	c.err = err
	fmt.Fprintf(c.Stderr, "codriver-ci: %v\n", err)
}

// Done returns the process exit code for the command.
func (c *Cmd) Done(code int) int {
	if c.err != nil {
		return ExitFail
	}
	return code
}

// P prints to stdout.
func (c *Cmd) P(format string, args ...any) { fmt.Fprintf(c.Stdout, format, args...) }

// PL prints a line to stdout.
func (c *Cmd) PL(args ...any) { fmt.Fprintln(c.Stdout, args...) }

// PE prints to stderr.
func (c *Cmd) PE(format string, args ...any) { fmt.Fprintf(c.Stderr, format, args...) }

// PEL prints a line to stderr.
func (c *Cmd) PEL(args ...any) { fmt.Fprintln(c.Stderr, args...) }

// Run executes a child process and records a failure for a non-zero status.
func (c *Cmd) Run(name string, args ...string) Result {
	res := c.RunIn(c.Root, nil, name, args...)
	if res.Err != nil {
		c.fail(fmt.Errorf("%s: %w", name, res.Err))
	} else if res.ExitCode != 0 {
		c.fail(fmt.Errorf("%s exited %d: %s", name, res.ExitCode, strings.TrimSpace(res.Stderr)))
	}
	return res
}

// RunRes executes a child process without recording its status.
func (c *Cmd) RunRes(name string, args ...string) Result { return c.RunIn(c.Root, nil, name, args...) }

// RunIn executes a child process in dir with an explicit environment.
func (c *Cmd) RunIn(dir string, env []string, name string, args ...string) Result {
	if c.err != nil {
		return Result{ExitCode: -1}
	}
	return c.Runner.Run(context.Background(), name, args, dir, env)
}

// Go runs the go tool with args.
func (c *Cmd) Go(args ...string) Result { return c.Run("go", args...) }

// GoRes runs the go tool without recording failure.
func (c *Cmd) GoRes(args ...string) Result { return c.RunRes("go", args...) }

// GoEnv returns one go env value (empty on failure).
func (c *Cmd) GoEnv(key string) string {
	res := c.GoRes("env", key)
	if res.ExitCode != 0 || res.Err != nil {
		return ""
	}
	return strings.TrimSpace(res.Stdout)
}

// ReadFile reads a file, recording a failure on error.
func (c *Cmd) ReadFile(path string) []byte {
	if c.err != nil {
		return nil
	}
	b, err := c.FS.ReadFile(path)
	if err != nil {
		c.fail(err)
		return nil
	}
	return b
}

// TryReadFile reads a file and reports whether it succeeded.
func (c *Cmd) TryReadFile(path string) ([]byte, bool) {
	if c.err != nil {
		return nil, false
	}
	b, err := c.FS.ReadFile(path)
	if err != nil {
		return nil, false
	}
	return b, true
}

// WriteFile writes a file, recording a failure on error.
func (c *Cmd) WriteFile(path string, data []byte, mode os.FileMode) {
	if c.err != nil {
		return
	}
	if err := c.FS.WriteFile(path, data, mode); err != nil {
		c.fail(err)
	}
}

// WriteJSON writes Python-compatible JSON with the given indentation.
func (c *Cmd) WriteJSON(path string, v any, indent int) {
	c.WriteFile(path, MarshalPyJSON(v, indent), 0o644)
}

// WriteJSONLine writes Python-compatible JSON followed by a newline.
func (c *Cmd) WriteJSONLine(path string, v any, indent int) {
	c.WriteFile(path, append(MarshalPyJSON(v, indent), 0x0a), 0o644)
}

// MkdirAll creates a directory tree.
func (c *Cmd) MkdirAll(path string) {
	if c.err != nil {
		return
	}
	if err := c.FS.MkdirAll(path, 0o755); err != nil {
		c.fail(err)
	}
}

// RemoveAll removes a path tree.
func (c *Cmd) RemoveAll(path string) {
	if c.err != nil {
		return
	}
	if err := c.FS.RemoveAll(path); err != nil {
		c.fail(err)
	}
}

// Remove removes one path, ignoring a missing file.
func (c *Cmd) Remove(path string) {
	if c.err != nil {
		return
	}
	if err := c.FS.Remove(path); err != nil && !os.IsNotExist(err) {
		c.fail(err)
	}
}

// Rename renames a path.
func (c *Cmd) Rename(from, to string) {
	if c.err != nil {
		return
	}
	if err := c.FS.Rename(from, to); err != nil {
		c.fail(err)
	}
}

// Chmod changes file permissions.
func (c *Cmd) Chmod(path string, mode os.FileMode) {
	if c.err != nil {
		return
	}
	if err := c.FS.Chmod(path, mode); err != nil {
		c.fail(err)
	}
}

// Stat stats a path.
func (c *Cmd) Stat(path string) (os.FileInfo, bool) {
	if c.err != nil {
		return nil, false
	}
	info, err := c.FS.Stat(path)
	if err != nil {
		return nil, false
	}
	return info, true
}

// Exists reports whether path exists.
func (c *Cmd) Exists(path string) bool {
	_, ok := c.Stat(path)
	return ok
}

// IsDir reports whether path is an existing directory.
func (c *Cmd) IsDir(path string) bool {
	info, ok := c.Stat(path)
	return ok && info.IsDir()
}

// IsFile reports whether path is an existing regular file.
func (c *Cmd) IsFile(path string) bool {
	info, ok := c.Stat(path)
	return ok && info.Mode().IsRegular()
}

// ReadDirEntries lists a directory (nil on failure).
func (c *Cmd) ReadDirEntries(path string) []os.DirEntry {
	entries, err := c.FS.ReadDir(path)
	if err != nil {
		c.fail(err)
	}
	return entries
}

// ListDirNames returns sorted entry names of a directory. A missing or
// unreadable directory yields an empty list, mirroring glob semantics (it must
// not poison the sticky error).
func (c *Cmd) ListDirNames(path string) []string {
	if c.err != nil {
		return nil
	}
	entries, err := c.FS.ReadDir(path)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

// CopyFile copies one file.
func (c *Cmd) CopyFile(src, dst string) {
	data := c.ReadFile(src)
	if c.err != nil {
		return
	}
	mode := os.FileMode(0o644)
	if info, ok := c.Stat(src); ok {
		mode = info.Mode().Perm()
	}
	c.WriteFile(dst, data, mode)
}

// CopyTree recursively copies src into dst (dst is created).
func (c *Cmd) CopyTree(src, dst string) {
	if c.err != nil {
		return
	}
	info, ok := c.Stat(src)
	if !ok {
		c.Failf("copy: missing %s", src)
		return
	}
	if !info.IsDir() {
		c.CopyFile(src, dst)
		return
	}
	c.MkdirAll(dst)
	for _, name := range c.ListDirNames(src) {
		if c.err != nil {
			return
		}
		c.CopyTree(filepath.Join(src, name), filepath.Join(dst, name))
	}
}

// Sha256File hashes a file and returns the lowercase hex digest.
func (c *Cmd) Sha256File(path string) string {
	data := c.ReadFile(path)
	if c.err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// TrySha256File hashes a file without recording a failure (probe only).
func (c *Cmd) TrySha256File(path string) string {
	b, ok := c.TryReadFile(path)
	if !ok {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// LookPath reports the path of an executable.
func (c *Cmd) LookPath(name string) (string, bool) {
	if c.err != nil {
		return "", false
	}
	p, err := c.Runner.LookPath(name)
	if err != nil {
		return "", false
	}
	return p, true
}

// Glob returns the paths matching a single-level glob pattern. The match runs
// against the injected FileSystem so tests and production see the same tree.
func (c *Cmd) Glob(pattern string) []string {
	dir, filePat := filepath.Split(pattern)
	if dir == "" {
		dir = "."
	}
	dir = filepath.Clean(dir)
	if _, ok := c.Stat(dir); !ok {
		return nil
	}
	var out []string
	for _, name := range c.ListDirNames(dir) {
		ok, err := filepath.Match(filePat, name)
		if err != nil || !ok {
			continue
		}
		out = append(out, filepath.Join(dir, name))
	}
	sort.Strings(out)
	return out
}

// GlobRecursive expands root recursively for files ending in suffix.
func (c *Cmd) GlobRecursive(root, suffix string) []string {
	return c.GlobRecursiveMatch(root, func(name string) bool { return strings.HasSuffix(name, suffix) })
}

// GlobRecursivePrefix expands root recursively for files starting with prefix.
func (c *Cmd) GlobRecursivePrefix(root, prefix string) []string {
	return c.GlobRecursiveMatch(root, func(name string) bool { return strings.HasPrefix(name, prefix) })
}

// GlobRecursiveMatch expands root recursively for files matching keep.
func (c *Cmd) GlobRecursiveMatch(root string, keep func(string) bool) []string {
	var out []string
	var walk func(dir string)
	walk = func(dir string) {
		for _, name := range c.ListDirNames(dir) {
			p := filepath.Join(dir, name)
			info, ok := c.Stat(p)
			if !ok {
				continue
			}
			if info.IsDir() {
				walk(p)
				continue
			}
			if keep(name) {
				out = append(out, p)
			}
		}
	}
	walk(root)
	sort.Strings(out)
	return out
}

// CommandPath returns the codriver-ci binary used to re-enter the tool.
func (c *Cmd) CommandPath() string {
	if c.Self != "" {
		return c.Self
	}
	return "codriver-ci"
}

// Exited reports whether the child already terminated.
func (p *realProcess) Exited() bool { return p.exited }

// MkdirTemp creates a temporary directory via the injected factory.
func (c *Cmd) MkdirTemp() (string, error) {
	if c.err != nil {
		return "", c.err
	}
	if c.TempDir == nil {
		return os.MkdirTemp("", "codriver-ci-")
	}
	return c.TempDir("", "codriver-ci-")
}
