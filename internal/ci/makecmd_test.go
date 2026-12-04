package ci

import (
	"errors"
	"strings"
	"testing"
)

func TestMakeTargets(t *testing.T) {
	// help / no target
	d, _, _ := testDeps(t)
	if code, out, _ := runCmd(t, d, "make"); code != ExitOK || !strings.Contains(out, "build-all") {
		t.Fatalf("make help: %d %q", code, out)
	}
	if code, _, _ := runCmd(t, d, "make", "help"); code != ExitOK {
		t.Fatal("make help target")
	}

	// unknown target
	d2, _, _ := testDeps(t)
	if code, _, errOut := runCmd(t, d2, "make", "nope"); code != ExitUsage || !strings.Contains(errOut, "unknown make target") {
		t.Fatalf("unknown target: %d %q", code, errOut)
	}

	// test target: forwards to go test and propagates the exit code
	d3, _, r3 := testDeps(t)
	r3.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test") {
			return Result{ExitCode: 0, Stdout: "ok"}
		}
		return Result{ExitCode: 0}
	}
	if code, out, _ := runCmd(t, d3, "make", "test"); code != ExitOK || !strings.Contains(out, "ok") {
		t.Fatalf("make test: %d %q", code, out)
	}
	d4, _, r4 := testDeps(t)
	r4.respond = func(line string) Result {
		if strings.HasPrefix(line, "go test") {
			return Result{ExitCode: 1, Stdout: "FAIL"}
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d4, "make", "test"); code != ExitFail {
		t.Fatal("make test must propagate a failure")
	}

	// clean removes the out dir (no error when absent)
	d5, fs5, _ := testDeps(t)
	seedRepo(fs5)
	if code, _, _ := runCmd(t, d5, "make", "clean"); code != ExitOK {
		t.Fatal("make clean")
	}
}

func TestMakeFlagErrors(t *testing.T) {
	for _, args := range [][]string{
		{"make", "--version"},
		{"make", "--out"},
		{"make", "a", "b"},
	} {
		d, _, _ := testDeps(t)
		if code, _, _ := runCmd(t, d, args...); code != ExitUsage {
			t.Fatalf("%v: want usage, got %d", args, code)
		}
	}
}

func TestMakeBuildTargets(t *testing.T) {
	// build / build-all / smoke / gate all delegate; assert they reach the runner and surface
	// a failure from the delegated command.
	for _, target := range []string{"build", "build-all", "smoke", "verify"} {
		d, fs, runner := testDeps(t)
		seedRepo(fs)
		runner.respond = func(line string) Result {
			if strings.Contains(line, "go build") || strings.Contains(line, "go vet") {
				return Result{ExitCode: 1, Stderr: "boom"}
			}
			return Result{ExitCode: 0}
		}
		code, _, _ := runCmd(t, d, "make", target)
		if code != ExitFail {
			t.Fatalf("%s: a delegated failure must fail the target, got %d", target, code)
		}
	}
}

func TestMakeVersionOutFlags(t *testing.T) {
	// --version/--out reach the delegated build; --version without a value is a usage error.
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	var sawVersion, sawOut bool
	runner.respond = func(line string) Result {
		if strings.Contains(line, "1.2.3") {
			sawVersion = true
		}
		if strings.Contains(line, "/tmp/outx") {
			sawOut = true
		}
		return Result{ExitCode: 0}
	}
	if code, _, _ := runCmd(t, d, "make", "build", "--version", "1.2.3", "--out", "/tmp/outx"); code != ExitOK {
		t.Fatalf("make build with flags: %d", code)
	}
	if !sawVersion || !sawOut {
		t.Fatalf("flags not forwarded: version=%v out=%v", sawVersion, sawOut)
	}
	// smoke: with a successful build the smoke phase must start (it prints "[smoke] <bin>").
	ds, fss, runners := testDeps(t)
	seedRepo(fss)
	runners.respond = func(line string) Result { return Result{ExitCode: 0, Stdout: "ATS Co-Driver"} }
	code, out, _ := runCmd(t, ds, "make", "smoke")
	if code == ExitUsage {
		t.Fatalf("make smoke must not be a usage error")
	}
	if out == "" {
		t.Fatal("make smoke produced no output")
	}

	// "gate" is report-only by contract: a red gate must NOT fail the target.
	dg, fsg, runnerg := testDeps(t)
	seedRepo(fsg)
	runnerg.respond = func(line string) Result { return Result{ExitCode: 1, Stderr: "red"} }
	if code, _, _ := runCmd(t, dg, "make", "gate"); code != ExitOK {
		t.Fatalf("gate is report-only and must exit 0, got %d", code)
	}
	_ = errors.New
}
