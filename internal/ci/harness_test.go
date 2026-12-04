package ci

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// memFS is an in-memory FileSystem for unit tests.
type memFS struct {
	mu    sync.Mutex
	files map[string][]byte
	modes map[string]os.FileMode
	dirs  map[string]bool
	// errs injects failures per operation key ("read:path", "write:path", ...).
	errs map[string]error
	// writers records OpenWriter paths (unused by the current commands).
	writers []string
}

func newMemFS() *memFS {
	return &memFS{files: map[string][]byte{}, modes: map[string]os.FileMode{},
		dirs: map[string]bool{"/": true}, errs: map[string]error{}}
}

func (m *memFS) failOp(op, path string, err error) { m.errs[op+":"+path] = err }

func (m *memFS) opErr(op, path string) error { return m.errs[op+":"+path] }

func (m *memFS) ReadFile(p string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("read", p); err != nil {
		return nil, err
	}
	b, ok := m.files[p]
	if !ok {
		return nil, &os.PathError{Op: "open", Path: p, Err: os.ErrNotExist}
	}
	return append([]byte{}, b...), nil
}

func (m *memFS) WriteFile(p string, b []byte, mode os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("write", p); err != nil {
		return err
	}
	m.files[p] = append([]byte{}, b...)
	m.modes[p] = mode
	parent := filepath.Dir(p)
	for parent != "/" && parent != "." {
		m.dirs[parent] = true
		parent = filepath.Dir(parent)
	}
	return nil
}

func (m *memFS) MkdirAll(p string, mode os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("mkdir", p); err != nil {
		return err
	}
	m.dirs[p] = true
	return nil
}

func (m *memFS) RemoveAll(p string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("removeall", p); err != nil {
		return err
	}
	for k := range m.files {
		if k == p || strings.HasPrefix(k, p+"/") {
			delete(m.files, k)
			delete(m.modes, k)
		}
	}
	for k := range m.dirs {
		if k == p || strings.HasPrefix(k, p+"/") {
			delete(m.dirs, k)
		}
	}
	return nil
}

func (m *memFS) Remove(p string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("remove", p); err != nil {
		return err
	}
	if _, ok := m.files[p]; !ok {
		return &os.PathError{Op: "remove", Path: p, Err: os.ErrNotExist}
	}
	delete(m.files, p)
	delete(m.modes, p)
	return nil
}

func (m *memFS) Rename(a, b string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("rename", a); err != nil {
		return err
	}
	v, ok := m.files[a]
	if !ok {
		return &os.PathError{Op: "rename", Path: a, Err: os.ErrNotExist}
	}
	m.files[b] = v
	m.modes[b] = m.modes[a]
	delete(m.files, a)
	delete(m.modes, a)
	return nil
}

func (m *memFS) Stat(p string) (os.FileInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("stat", p); err != nil {
		return nil, err
	}
	if b, ok := m.files[p]; ok {
		return fakeInfo{name: filepath.Base(p), size: int64(len(b)), mode: m.modes[p]}, nil
	}
	if m.dirs[p] {
		return fakeInfo{name: filepath.Base(p), dir: true, mode: os.ModeDir | 0o755}, nil
	}
	return nil, &os.PathError{Op: "stat", Path: p, Err: os.ErrNotExist}
}

func (m *memFS) ReadDir(p string) ([]os.DirEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("readdir", p); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []os.DirEntry
	prefix := p
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	for k := range m.files {
		if strings.HasPrefix(k, prefix) {
			rest := strings.TrimPrefix(k, prefix)
			name := strings.SplitN(rest, "/", 2)[0]
			if seen[name] {
				continue
			}
			seen[name] = true
			if strings.Contains(rest, "/") {
				out = append(out, fakeDirEntry{name: name, dir: true})
			} else {
				out = append(out, fakeDirEntry{name: name})
			}
		}
	}
	for k := range m.dirs {
		if strings.HasPrefix(k, prefix) && k != p {
			rest := strings.TrimPrefix(k, prefix)
			name := strings.SplitN(rest, "/", 2)[0]
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, fakeDirEntry{name: name, dir: true})
		}
	}
	if len(out) == 0 && !m.dirs[p] {
		return nil, &os.PathError{Op: "readdir", Path: p, Err: os.ErrNotExist}
	}
	return out, nil
}

func (m *memFS) Chmod(p string, mode os.FileMode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("chmod", p); err != nil {
		return err
	}
	m.modes[p] = mode
	return nil
}

func (m *memFS) Symlink(oldname, newname string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.opErr("symlink", newname); err != nil {
		return err
	}
	m.files[newname] = []byte("symlink:" + oldname)
	m.modes[newname] = os.ModeSymlink | 0o777
	return nil
}

type fakeInfo struct {
	name string
	size int64
	mode os.FileMode
	dir  bool
}

func (f fakeInfo) Name() string { return f.name }
func (f fakeInfo) Size() int64  { return f.size }
func (f fakeInfo) Mode() os.FileMode {
	if f.mode == 0 {
		return 0o644
	}
	return f.mode
}
func (f fakeInfo) ModTime() time.Time { return time.Unix(0, 0) }
func (f fakeInfo) IsDir() bool        { return f.dir }
func (f fakeInfo) Sys() any           { return nil }

type fakeDirEntry struct {
	name string
	dir  bool
}

func (f fakeDirEntry) Name() string               { return f.name }
func (f fakeDirEntry) IsDir() bool                { return f.dir }
func (f fakeDirEntry) Type() os.FileMode          { return 0 }
func (f fakeDirEntry) Info() (os.FileInfo, error) { return fakeInfo{name: f.name, dir: f.dir}, nil }

// fakeRunner is a scripted Runner.
type fakeRunner struct {
	mu    sync.Mutex
	calls []string
	// respond returns the Result for one command line (name + args joined by spaces).
	respond func(line string) Result
	// startErr injects a Start failure.
	startErr error
	// proc is the Process returned by Start.
	proc Process
	// startWrites is written to stdout when Start is called (scripted child output).
	startWrites string
	// lookup maps executables to paths.
	lookup map[string]string
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{respond: func(string) Result { return Result{} }, lookup: map[string]string{}}
}

func (f *fakeRunner) Run(ctx context.Context, name string, args []string, dir string, env []string) Result {
	f.mu.Lock()
	line := name
	if len(args) > 0 {
		line += " " + strings.Join(args, " ")
	}
	f.calls = append(f.calls, line)
	f.mu.Unlock()
	return f.respond(line)
}

func (f *fakeRunner) Start(ctx context.Context, name string, args []string, dir string, env []string, stdout, stderr io.Writer) (Process, error) {
	f.mu.Lock()
	line := name
	if len(args) > 0 {
		line += " " + strings.Join(args, " ")
	}
	f.calls = append(f.calls, "start "+line)
	f.mu.Unlock()
	if f.startWrites != "" && stdout != nil {
		_, _ = stdout.Write([]byte(f.startWrites))
	}
	if f.startErr != nil {
		return nil, f.startErr
	}
	if f.proc != nil {
		return f.proc, nil
	}
	return &fakeProcess{}, nil
}

func (f *fakeRunner) LookPath(name string) (string, error) {
	if p, ok := f.lookup[name]; ok {
		return p, nil
	}
	return "", errors.New("not found: " + name)
}

func (f *fakeRunner) hasCall(prefix string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

// fakeProcess is a controllable Process.
type fakeProcess struct {
	sig    []os.Signal
	code   int
	waited bool
	exited bool
}

func (p *fakeProcess) Signal(s os.Signal) error { p.sig = append(p.sig, s); return nil }

func (p *fakeProcess) Wait() (int, error) {
	p.waited = true
	p.exited = true
	return p.code, nil
}

func (p *fakeProcess) Exited() bool { return p.exited }

// testDeps builds a fully faked Deps rooted at a temp directory.
func testDeps(t *testing.T) (*Deps, *memFS, *fakeRunner) {
	t.Helper()
	fs := newMemFS()
	runner := newFakeRunner()
	root := "/repo"
	d := &Deps{
		Stdout:  io.Discard,
		Stderr:  io.Discard,
		FS:      fs,
		Runner:  runner,
		Env:     func(string) string { return "" },
		Now:     func() time.Time { return time.Unix(1700000000, 0).UTC() },
		Sleep:   func(time.Duration) {},
		HTTPGet: func(url string, timeout time.Duration) (int, []byte, error) { return 200, []byte("{}"), nil },
		Listen:  func(network, addr string) (net.Listener, error) { return nil, errors.New("busy") },
		GOOS:    "darwin",
		GOARCH:  "arm64",
		Root:    root,
		Self:    "/repo/codriver-ci",
		TempDir: func(dir, pattern string) (string, error) { return "/tmp/test-tmp", nil },
	}
	return d, fs, runner
}

// runCmd executes one subcommand against faked deps and returns the exit code,
// stdout and stderr.
func runCmd(t *testing.T, d *Deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errb strings.Builder
	d.Stdout = &out
	d.Stderr = &errb
	code := Main(args, d)
	return code, out.String(), errb.String()
}
