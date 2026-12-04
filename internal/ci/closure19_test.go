package ci

import (
	"errors"
	"strings"
	"testing"
)

// TestHeadN covers the truncation helper.
func TestHeadN(t *testing.T) {
	if got := headN([]any{1, 2, 3}, 2); len(got) != 2 {
		t.Fatalf("headN = %v", got)
	}
	if got := headN([]any{1}, 5); len(got) != 1 {
		t.Fatalf("headN short = %v", got)
	}
}

// TestProductionCoverLoc covers every decision branch.
func TestProductionCoverLoc(t *testing.T) {
	for _, tc := range []struct {
		line   string
		wantOK bool
		wantF  string
	}{
		{"internal/a.go:1.1,2.2 1 1", true, "internal/a.go"},
		{"ats-co-driver/cmd/b.go:1.1,2.2 1 1", true, "cmd/b.go"},
		{"other/pkg.go:1.1,2.2 1 1", false, ""},
		{"nocolon 1 1", false, ""},
		{"internal/a.go:1.1,2.2 x 1", false, ""},
	} {
		f, _, ok := productionCoverLoc(tc.line)
		if ok != tc.wantOK || f != tc.wantF {
			t.Fatalf("%q -> %q %v", tc.line, f, ok)
		}
	}
}

// TestEffectiveBlockCoverage covers the clamp.
func TestEffectiveBlockCoverage(t *testing.T) {
	per := map[string]*coverageFileStat{
		"a": {ExemptBlocks: 5, BlocksCovered: 2},
		"b": {ExemptBlocks: 1, BlocksCovered: 9},
	}
	if got := effectiveBlockCoverage(3, per); got != 0 {
		t.Fatalf("clamp = %d", got)
	}
	if got := effectiveBlockCoverage(100, per); got != 97 {
		t.Fatalf("sub = %d", got)
	}
}

// TestRelOrSelf covers both outcomes.
func TestRelOrSelf(t *testing.T) {
	if got := relOrSelf("/repo", "/repo/x.json"); got != "x.json" {
		t.Fatalf("rel = %q", got)
	}
	if got := relOrSelf("/repo/a", "/other/b"); !strings.HasPrefix(got, "..") {
		t.Fatalf("up = %q", got)
	}
}

// TestGapRowLess covers all three comparators.
func TestGapRowLess(t *testing.T) {
	a := gapRow{pkg: "a", uncovered: 5, blocksUncovered: 1}
	b := gapRow{pkg: "b", uncovered: 3, blocksUncovered: 9}
	if !gapRowLess(a, b) || gapRowLess(b, a) {
		t.Fatal("statements order")
	}
	c := gapRow{pkg: "c", uncovered: 5, blocksUncovered: 9}
	if !gapRowLess(c, a) || gapRowLess(a, c) {
		t.Fatal("blocks order")
	}
	d := gapRow{pkg: "d", uncovered: 5, blocksUncovered: 1}
	if !gapRowLess(a, d) || gapRowLess(d, a) {
		t.Fatal("name order")
	}
}

// TestBuildMacPackageSidecarFail covers the sidecar build failure.
func TestBuildMacPackageSidecarFail(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go build -o /repo/bin/plugin-sidecar") {
			return Result{ExitCode: 1, Stderr: "sidecar boom"}
		}
		return Result{ExitCode: 0}
	}
	if code := buildMacPackage(NewCmd(d), "/repo/bin", "1.0.0", "c"); code != ExitFail {
		t.Fatal("sidecar fail")
	}
}

// TestBuildMacPackageRunFail covers the codriver-build failure.
func TestBuildMacPackageRunFail(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go run ./cmd/codriver-build build") {
			return Result{ExitCode: 1, Stderr: "cb boom"}
		}
		return Result{ExitCode: 0}
	}
	if code := buildMacPackage(NewCmd(d), "/repo/bin", "1.0.0", "c"); code != ExitFail {
		t.Fatal("run fail")
	}
}

// TestBuildMacPackageShimFlag covers the shim-flag append and copy loop.
func TestBuildMacPackageShimFlag(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	_ = fs.WriteFile("/repo/plugin-shim/out/libats_codriver_shim.dylib", []byte("s"), 0o644)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go run ./cmd/codriver-build build") {
			_ = fs.WriteFile("/repo/bin/package/ATS Co-Driver.app/Info.plist", []byte("p"), 0o644)
		}
		return Result{ExitCode: 0}
	}
	if code := buildMacPackage(NewCmd(d), "/repo/bin", "1.0.0", "c"); code != ExitOK {
		t.Fatal("shim flag")
	}
	found := false
	for _, call := range runner.calls {
		if strings.Contains(call, "--plugin-shim plugin-shim/out/libats_codriver_shim.dylib") {
			found = true
		}
	}
	if !found {
		t.Fatalf("shim flag missing: %v", runner.calls)
	}
	if _, err := fs.ReadFile("/repo/bin/ATS Co-Driver.app/Info.plist"); err != nil {
		t.Fatal("copy loop")
	}
}

// TestBuildLinuxTarPkgFail covers the package-linux failure.
func TestBuildLinuxTarPkgFail(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(line string) Result {
		if strings.HasPrefix(line, "go build -trimpath") {
			return Result{ExitCode: 1, Stderr: "pkg boom"}
		}
		return Result{ExitCode: 0}
	}
	if code := buildLinuxTar(NewCmd(d), "/repo/bin", "1.0.0"); code != ExitFail {
		t.Fatal("linux tar fail")
	}
}

// TestBuildLinuxTarSuccess covers the success path.
func TestBuildLinuxTarSuccess(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = pkgRunner(nil)
	if code := buildLinuxTar(NewCmd(d), "/repo/bin", "1.0.0"); code != ExitOK {
		t.Fatal("linux tar ok")
	}
}

var _ = errors.New
