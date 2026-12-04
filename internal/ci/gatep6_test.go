package ci

import (
	"strings"
	"testing"
)

func gateRunner(over map[string]Result) func(string) Result {
	return func(line string) Result {
		for prefix, res := range over {
			if strings.HasPrefix(line, prefix) {
				return res
			}
		}
		return Result{ExitCode: 0}
	}
}

func TestGateP6DryRun(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	code, out, _ := runCmd(t, d, "gate-p6", "--dry-run")
	if code != ExitOK || !strings.Contains(out, "[gate-p6] report-only OK") {
		t.Fatalf("dry-run: %d %s", code, out)
	}
	if !strings.Contains(out, "skipped (dry-run)") {
		t.Fatalf("missing skip: %s", out)
	}
	b, err := fs.ReadFile("/repo/tests/reports/p6-gate.json")
	if err != nil || !strings.Contains(string(b), "p6-gate/v1") {
		t.Fatalf("report: %s %v", b, err)
	}
}

func TestGateP6StrictDryRun(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	code, out, _ := runCmd(t, d, "gate-p6", "--dry-run", "--strict")
	if code != ExitOK || !strings.Contains(out, "[G10] report") {
		t.Fatalf("strict dry-run: %d %s", code, out)
	}
	_ = fs
}

func TestGateP6Full(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports/p6-coverage", 0o755)
	_ = fs.WriteFile("/repo/tests/reports/p6-coverage.json", []byte("{\"ok\":true}"), 0o644)
	_ = fs.WriteFile("/repo/mainrepo/docs/refactor/evidence/p5/diff-ledger-final.json", []byte("{\"unregistered\":0,\"entries\":[]}"), 0o644)
	for _, p := range []string{
		"/repo/mainrepo/docs/refactor/reports/p5-final-summary.md",
		"/repo/mainrepo/docs/refactor/reports/p5-t5-summary.md",
		"/repo/mainrepo/docs/refactor/evidence/p5/INDEX.md",
		"/repo/mainrepo/docs/refactor/reports/p6-w4a-gate-ci.md",
	} {
		_ = fs.WriteFile(p, []byte("x"), 0o644)
	}
	runner.respond = gateRunner(nil)
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports")
	if code != ExitOK || !strings.Contains(out, "[gate-p6] report-only OK") {
		t.Fatalf("gate: %d %s", code, out)
	}
	for _, want := range []string{"[G1]", "[G2]", "[G5]", "[G6]", "[G7]", "[G8]", "[G9]", "[G10]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in %s", want, out)
		}
	}
}

func TestGateP6Failures(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--skip-tests")
	if code != ExitOK {
		t.Fatalf("gate: %d %s", code, out)
	}
	runner.respond = func(string) Result { return Result{ExitCode: 1} }
	code, out, _ = runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--strict")
	if code != ExitFail {
		t.Fatalf("strict failure: %d", code)
	}
	if !strings.Contains(out, "FAIL") {
		t.Fatalf("out = %s", out)
	}
}

func TestGateP6PartialAndFlags(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	_ = fs.WriteFile("/repo/tests/reports/p6-coverage.json", []byte("{\"ok\":false}"), 0o644)
	runner.respond = gateRunner(nil)
	code, out, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--with-race", "--skip-tests")
	if code != ExitOK || !strings.Contains(out, "PARTIAL (existing coverage below target)") {
		t.Fatalf("partial: %d %s", code, out)
	}
	if code, _, _ := runCmd(t, d, "gate-p6", "--report-dir"); code != ExitUsage {
		t.Fatal("usage")
	}
	if code, _, _ := runCmd(t, d, "gate-p6", "--bogus"); code != ExitUsage {
		t.Fatal("unknown arg")
	}
}

func TestGateP6JSONQuiet(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	runner.respond = gateRunner(nil)
	code, out, _ := runCmd(t, d, "gate-p6", "--dry-run", "--json", "--quiet")
	if code != ExitOK {
		t.Fatalf("json: %d %s", code, out)
	}
}

func TestGateP6EnvMainRepo(t *testing.T) {
	d, fs, runner := testDeps(t)
	_ = fs.MkdirAll("/repo/tests/reports", 0o755)
	_ = fs.WriteFile("/ws/docs/refactor/evidence/p5/diff-ledger-final.json", []byte("{}"), 0o644)
	_ = fs.WriteFile("/ws/docs/refactor/reports/p5-final-summary.md", []byte("x"), 0o644)
	_ = fs.WriteFile("/ws/docs/refactor/reports/p5-t5-summary.md", []byte("x"), 0o644)
	_ = fs.WriteFile("/ws/docs/refactor/evidence/p5/INDEX.md", []byte("x"), 0o644)
	_ = fs.WriteFile("/ws/docs/refactor/reports/p6-w4a-gate-ci.md", []byte("x"), 0o644)
	d.Env = func(k string) string {
		if k == "GITHUB_WORKSPACE" {
			return "/ws"
		}
		return ""
	}
	runner.respond = gateRunner(nil)
	code, _, _ := runCmd(t, d, "gate-p6", "--report-dir", "/repo/tests/reports", "--dry-run")
	if code != ExitOK {
		t.Fatalf("env main repo: %d", code)
	}
}

func TestGateSummary(t *testing.T) {
	got := gateSummary([]string{"G1", "G2"}, map[string]string{"G1": "pass", "G2": "fail"})
	if got != "G1=pass, G2=fail" {
		t.Fatalf("gateSummary = %q", got)
	}
}
