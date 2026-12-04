package ci

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// shimOut returns the plugin-shim output directory.
func shimOut(c *Cmd) string { return filepath.Join(c.Root, "plugin-shim", "out") }

// shimInclude returns the SCS SDK include directory.
func shimInclude(c *Cmd) string { return filepath.Join(c.Root, "assets", "plugin-sdk", "include") }

// runShimBuild ports plugin-shim/build.sh (macOS .dylib / Linux .so).
func runShimBuild(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	here := filepath.Join(c.Root, "plugin-shim")
	out := shimOut(c)
	c.MkdirAll(out)
	src := filepath.Join(here, "shim.cpp")
	inc := shimInclude(c)
	switch c.GOOS {
	case "darwin":
		target := filepath.Join(out, "libats_codriver_shim.dylib")
		c.Run("clang++", "-std=c++17", "-O2", "-fPIC", "-dynamiclib", "-arch", "x86_64", "-pthread",
			"-I", inc, "-o", target, src)
		if c.Failed() {
			return ExitFail
		}
		c.PL("built " + target)
	case "linux":
		target := filepath.Join(out, "libats_codriver_shim.so")
		c.Run("clang++", "-std=c++17", "-O2", "-fPIC", "-shared", "-pthread",
			"-I", inc, "-o", target, src)
		if c.Failed() {
			return ExitFail
		}
		c.PL("built " + target)
	default:
		c.PEL("unsupported build host: " + c.GOOS)
		return ExitFail
	}
	return c.Done(ExitOK)
}

// runShimBuildWindows ports plugin-shim/build-windows.sh (mingw-w64).
func runShimBuildWindows(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	here := filepath.Join(c.Root, "plugin-shim")
	out := shimOut(c)
	c.MkdirAll(out)
	target := filepath.Join(out, "ats_codriver_shim.dll")
	c.Run("x86_64-w64-mingw32-g++", "-std=c++17", "-O2", "-shared",
		"-static-libgcc", "-static-libstdc++",
		"-I", shimInclude(c),
		"-o", target, filepath.Join(here, "shim.cpp"), "-lws2_32")
	if c.Failed() {
		return ExitFail
	}
	c.PL("built " + target)
	return c.Done(ExitOK)
}

// shimCoverageExempt is the platform exemption list: lines no host on this platform can
// execute. Empty by default (see plugin-shim/COVERAGE.md); add "<line>:<reason>" entries.
var shimCoverageExempt []string

// shimCoverageExemptMax caps the number of exemptions so they cannot silently accumulate.
var shimCoverageExemptMax = 0

// shimCoverageMinLines / shimCoverageMinBranches are the strict gate thresholds.
var (
	shimCoverageMinLines    = 95.0
	shimCoverageMinBranches = 85.0
)

// runShimCoverage ports plugin-shim/coverage.sh: two instrumented builds (the shipped
// dylib driven by the SDK hosts, plus the fault-injection host_cov), merged profiles,
// line/branch gate with platform exemptions.
func runShimCoverage(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	here := filepath.Join(c.Root, "plugin-shim")
	r := filepath.Join(c.Root, "tests", "reports")
	fakehost := filepath.Join(c.Root, "tests", "plugin", "fakehost")
	c.MkdirAll(r)
	prof := filepath.Join(r, "shim-profraw")
	c.RemoveAll(prof)
	c.MkdirAll(prof)

	arch := []string{}
	if c.GOOS == "darwin" {
		arch = []string{"-arch", "x86_64"}
	}
	cfail := func(format string, a ...any) int {
		c.PE("coverage: "+format+"\n", a...)
		return ExitFail
	}
	buildLog := filepath.Join(r, "shim-cov-build.log")
	c.WriteFile(buildLog, nil, 0o644)

	// 1. Instrumented artifacts: the shipped dylib and the fault-injection host.
	covlib := filepath.Join(r, "libshim-cov.dylib")
	buildArgs := append([]string{"-std=c++17", "-O1", "-g", "-fPIC"}, arch...)
	buildArgs = append(buildArgs, "-dynamiclib", "-pthread", "-I", shimInclude(c),
		"-fprofile-instr-generate", "-fcoverage-mapping", "-o", covlib, filepath.Join(here, "shim.cpp"))
	if res := c.RunRes("xcrun", append([]string{"clang++"}, buildArgs...)...); res.ExitCode != 0 || res.Err != nil {
		c.AppendFile(buildLog, res.Stdout+res.Stderr)
		return cfail("build cov dylib failed")
	}
	hostCov := filepath.Join(r, "host_cov-cov")
	hcArgs := append([]string{"-std=c++17", "-O1", "-g"}, arch...)
	hcArgs = append(hcArgs, "-DSHIM_TEST_FAULTS", "-I", shimInclude(c),
		"-I", fakehost, "-I", here,
		"-fprofile-instr-generate", "-fcoverage-mapping", "-o", hostCov,
		filepath.Join(fakehost, "host_cov.cpp"))
	if res := c.RunRes("xcrun", append([]string{"clang++"}, hcArgs...)...); res.ExitCode != 0 || res.Err != nil {
		c.AppendFile(buildLog, res.Stdout+res.Stderr)
		return cfail("build cov host_cov failed")
	}

	// 2. Every driver binary must exist (built by tests/plugin/fakehost/build.sh).
	fhOut := filepath.Join(fakehost, "out")
	for _, bin := range []string{"host_rounds", "host_run", "host_cov"} {
		if !c.Exists(filepath.Join(fhOut, bin)) {
			return cfail("missing %s (run bash tests/plugin/fakehost/build.sh)", filepath.Join(fhOut, bin))
		}
	}

	// 3. Exercise. Each driver gets its own profile prefix; the merge is sparse.
	baseEnv := append(os.Environ(), "LLVM_PROFILE_FILE="+filepath.Join(prof, "dll-%p.profraw"))
	res := c.RunIn(c.Root, baseEnv, filepath.Join(fhOut, "host_rounds"), covlib, "--rounds", "20")
	if res.ExitCode != 0 {
		return cfail("host_rounds failed")
	}
	runEnv := append(os.Environ(), "LLVM_PROFILE_FILE="+filepath.Join(prof, "run-%p.profraw"))
	res = c.RunIn(c.Root, runEnv, filepath.Join(fhOut, "host_run"), covlib, "--run", "1")
	if res.ExitCode != 0 {
		return cfail("host_run failed")
	}

	// Connected path: sidecar + host_run (sender/reader/events/config/press/ready).
	sock := "/tmp/ats-shimcov.sock"
	c.Remove(sock)
	sidecar := filepath.Join(c.Root, "tests", "plugin", "bin", "plugin-sidecar")
	proc, err := c.Runner.Start(context.Background(), sidecar,
		[]string{"-ipc", "unix:" + sock, "-http", "127.0.0.1:25693"}, c.Root, nil, io.Discard, io.Discard)
	if err != nil {
		return cfail("sidecar start: %v", err)
	}
	c.Sleep(400 * time.Millisecond)
	liveEnv := append(os.Environ(), "LLVM_PROFILE_FILE="+filepath.Join(prof, "live-%p.profraw"),
		"CODRIVER_PLUGIN_IPC=unix:"+sock)
	res = c.RunIn(c.Root, liveEnv, filepath.Join(fhOut, "host_run"), covlib, "--run", "2")
	_ = proc.Signal(syscall.SIGTERM)
	_, _ = proc.Wait()
	if res.ExitCode != 0 {
		return cfail("host_run (connected) failed")
	}

	// Fault-injection host: deterministic coverage of the defensive paths.
	hostLog := filepath.Join(r, "shim-cov-hostcov.log")
	hcEnv := append(os.Environ(), "LLVM_PROFILE_FILE="+filepath.Join(prof, "hostcov-%p.profraw"))
	res = c.RunIn(c.Root, hcEnv, hostCov)
	if res.ExitCode != 0 {
		c.WriteFile(hostLog, []byte(res.Stdout+res.Stderr), 0o644)
		tail := lastLines(res.Stdout+res.Stderr, 20)
		for _, line := range tail {
			c.PEL(line)
		}
		return cfail("host_cov failed")
	}

	// 4. Merge and report.
	profdata := filepath.Join(r, "shim.profdata")
	raws := c.Glob(filepath.Join(prof, "*.profraw"))
	if len(raws) == 0 {
		return cfail("no profile data collected")
	}
	mergeArgs := append([]string{"llvm-profdata", "merge", "-sparse"}, raws...)
	mergeArgs = append(mergeArgs, "-o", profdata)
	if res := c.RunRes("xcrun", mergeArgs...); res.ExitCode != 0 || res.Err != nil {
		return cfail("profdata merge failed")
	}
	report := c.RunRes("xcrun", "llvm-cov", "report", hostCov, "-instr-profile="+profdata, filepath.Join(here, "shim.cpp"))
	c.WriteFile(filepath.Join(r, "shim-coverage.txt"), []byte(report.Stdout+report.Stderr), 0o644)
	export := c.RunRes("xcrun", "llvm-cov", "export", "-summary-only", hostCov,
		"-instr-profile="+profdata, filepath.Join(here, "shim.cpp"))
	if export.ExitCode != 0 || export.Err != nil {
		return cfail("llvm-cov export failed")
	}
	c.WriteFile(filepath.Join(r, "shim-coverage.json"), []byte(export.Stdout), 0o644)
	// Line detail is the artifact reviewers read for the before/after comparison.
	show := c.RunRes("xcrun", "llvm-cov", "show", hostCov, "-instr-profile="+profdata,
		"-show-branches=count", "-show-line-counts-or-regions",
		filepath.Join(here, "shim.cpp"), "--format=text")
	c.WriteFile(filepath.Join(r, "shim-coverage-lines.txt"), []byte(show.Stdout+show.Stderr), 0o644)

	// 5. Strict gate: recompute the totals, then fail unless lines/branches clear minimums.
	return shimCoverageGate(c, []byte(export.Stdout), filepath.Join(r, "shim-coverage-summary.json"), r)
}

// shimCoverageGate mirrors the python gate block of plugin-shim/coverage.sh.
func shimCoverageGate(c *Cmd, exportJSON []byte, summaryPath, reportDir string) int {
	doc, err := PyLoad(exportJSON)
	if err != nil {
		c.PE("coverage: bad llvm-cov json: %v\n", err)
		return ExitFail
	}
	data := getSlice(doc, "data")
	if len(data) == 0 || asObj(data[0]) == nil {
		c.PE("coverage: llvm-cov json has no data\n")
		return ExitFail
	}
	totals := asObj(mustGet(asObj(data[0]), "totals"))
	section := func(name string) *PyObj {
		sec := asObj(mustGet(totals, name))
		if sec == nil {
			return Obj("covered", 0, "count", 0, "percent", 0.0)
		}
		return Obj("covered", mustGet(sec, "covered"), "count", mustGet(sec, "count"), "percent", mustGet(sec, "percent"))
	}
	exempt := []any{}
	for _, entry := range shimCoverageExempt {
		lineText, reason, ok := strings.Cut(entry, ":")
		if !ok || !isDigits(lineText) || reason == "" {
			c.PE("coverage: bad EXEMPT entry %q (want \"<line>:<reason>\")\n", entry)
			return ExitFail
		}
		n, _ := strconv.Atoi(lineText)
		exempt = append(exempt, Obj("line", n, "reason", reason))
	}
	summary := Obj("lines", section("lines"), "branches", section("branches"), "exempt", exempt)
	c.WriteJSONLine(summaryPath, summary, 2)
	if b, ok := c.TryReadFile(summaryPath); ok {
		c.WriteFile(summaryPath, []byte(strings.TrimSuffix(string(b), "\n")), 0o644)
	}
	printed := Obj("lines", mustGet(summary, "lines"), "branches", mustGet(summary, "branches"))
	c.PL(string(MarshalPyJSON(printed, -1)))

	ok := true
	if len(exempt) > shimCoverageExemptMax {
		c.PL(fmtSprintf("GATE FAIL: %d exemptions listed, at most %d allowed", len(exempt), shimCoverageExemptMax))
		ok = false
	}
	for _, spec := range []struct {
		name    string
		minimum float64
	}{{"lines", shimCoverageMinLines}, {"branches", shimCoverageMinBranches}} {
		percent := asFloat(mustGet(asObj(mustGet(summary, spec.name)), "percent"))
		verdict := "ok"
		if percent < spec.minimum {
			verdict = "FAIL"
			ok = false
		}
		c.PL(fmtSprintf("GATE %s: %.2f%% (min %.0f%%) %s", spec.name, percent, spec.minimum, verdict))
	}
	summary.Set("gate", Obj("ok", ok, "min_lines", shimCoverageMinLines, "min_branches", shimCoverageMinBranches))
	c.WriteJSONLine(summaryPath, summary, 2)
	if b, ok := c.TryReadFile(summaryPath); ok {
		c.WriteFile(summaryPath, []byte(strings.TrimSuffix(string(b), "\n")), 0o644)
	}
	if !ok {
		c.PE("coverage: gate failed (lines >= %.0f%%, branches >= %.0f%% required)\n",
			shimCoverageMinLines, shimCoverageMinBranches)
		return ExitFail
	}
	c.PL("coverage: gate passed")
	_ = reportDir
	return c.Done(ExitOK)
}

// lastLines returns the final n lines of text.
func lastLines(text string, n int) []string {
	lines := splitLines(text)
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

// runFakehostBuild ports tests/plugin/fakehost/build.sh.
func runFakehostBuild(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	here := filepath.Join(c.Root, "tests", "plugin", "fakehost")
	out := filepath.Join(here, "out")
	c.MkdirAll(out)
	var arch []string
	stub := []string{}
	stubExt := ""
	switch c.GOOS {
	case "darwin":
		arch = []string{"-arch", "x86_64"}
		stub = []string{"-fvisibility=hidden", "-dynamiclib"}
		stubExt = "dylib"
	case "linux":
		stub = []string{"-fPIC", "-shared"}
		stubExt = "so"
	default:
		c.PEL("unsupported host " + c.GOOS)
		return ExitFail
	}
	base := append([]string{"-std=c++17", "-O1"}, arch...)
	stubArgs := append(append([]string{}, base...), stub...)
	stubArgs = append(stubArgs, "-o", filepath.Join(out, "stub_shim."+stubExt), filepath.Join(here, "stub_shim.cpp"))
	c.Run("clang++", stubArgs...)
	if c.Failed() {
		return ExitFail
	}
	sdk := shimInclude(c)
	shimDir := filepath.Join(c.Root, "plugin-shim")
	for _, src := range []string{"selfcheck", "fakehost"} {
		args := append(append([]string{}, base...), "-I", here, "-o", filepath.Join(out, src), filepath.Join(here, src+".cpp"))
		c.Run("clang++", args...)
		if c.Failed() {
			return ExitFail
		}
	}
	for _, src := range []string{"host_rounds", "host_run"} {
		args := append(append([]string{}, base...), "-I", sdk, "-I", shimDir, "-o", filepath.Join(out, src), filepath.Join(here, src+".cpp"))
		c.Run("clang++", args...)
		if c.Failed() {
			return ExitFail
		}
	}
	// host_cov compiles plugin-shim/shim.cpp into its own translation unit with the
	// fault-injection seam enabled (-DSHIM_TEST_FAULTS); the product dylib never defines it.
	hcArgs := append(append([]string{}, base...), "-DSHIM_TEST_FAULTS", "-I", sdk, "-I", here,
		"-I", shimDir, "-o", filepath.Join(out, "host_cov"), filepath.Join(here, "host_cov.cpp"))
	c.Run("clang++", hcArgs...)
	if c.Failed() {
		return ExitFail
	}
	c.PL("built")
	return c.Done(ExitOK)
}

// runP7HostBuild ports tests/plugin/p7/host/build.sh.
func runP7HostBuild(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	here := filepath.Join(c.Root, "tests", "plugin", "p7", "host")
	out := filepath.Join(here, "out")
	c.MkdirAll(out)
	arch := []string{}
	if c.GOOS == "darwin" {
		arch = []string{"-arch", "x86_64"}
	}
	target := filepath.Join(out, "realplugin_host")
	args2 := append([]string{"-std=c++17", "-O1"}, arch...)
	args2 = append(args2, "-I", shimInclude(c), "-o", target, filepath.Join(here, "realplugin_host.cpp"))
	c.Run("clang++", args2...)
	if c.Failed() {
		return ExitFail
	}
	c.PL("built " + target)
	return c.Done(ExitOK)
}

// runP7CI ports tests/plugin/p7/ci.sh.
func runP7CI(c *Cmd, args []string) int {
	if len(args) > 0 {
		c.PE("unknown arg: %s\n", args[0])
		return ExitUsage
	}
	c.Run("go", "build", "-o", "tests/plugin/bin/plugin-sidecar", "./cmd/plugin-sidecar")
	if c.Failed() {
		return ExitFail
	}
	if code := runShimBuildQuiet(c); code != ExitOK {
		return code
	}
	c.PL("[p7] host build")
	if code := runP7HostBuild(c, nil); code != ExitOK {
		return code
	}
	c.PL("[p7] go tests (real-plugin tests skip if game not installed; P7_REAL_PLUGIN overrides)")
	res := c.RunRes("go", "test", "-v", "./tests/plugin/p7/")
	c.PL(res.Stdout + res.Stderr)
	if res.ExitCode != 0 {
		return ExitFail
	}
	c.PL("[p7] OK")
	return c.Done(ExitOK)
}

// runShimBuildQuiet runs the shim build with output discarded.
func runShimBuildQuiet(c *Cmd) int {
	saved := c.Stdout
	c.Stdout = io.Discard
	code := runShimBuild(c, nil)
	c.Stdout = saved
	return code
}
