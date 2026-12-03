//go:build windows

package platform

import "testing"

type fakeExec struct {
	out  string
	code int
}

func (f fakeExec) Run(name string, args ...string) (string, int, error) { return f.out, f.code, nil }

func TestWindowsRuntimePathsAndProbe(t *testing.T) {
	env := map[string]string{"LOCALAPPDATA": "C:\\Users\\p\\AppData\\Local", "CODRIVER_HOME": ""}
	r := New(Config{Kind: KindWindows, Home: "C:\\Users\\p", Env: env, Exec: fakeExec{out: "amtrucks.exe 1234 Console 1 50,000 K", code: 0}})
	ud, err := r.UserDataDir()
	if err != nil || ud != "C:\\Users\\p\\AppData\\Local\\ATS Co-Driver" {
		t.Fatalf("userdata=%q err=%v", ud, err)
	}
	if !r.IsWindows() || !r.Supported() {
		t.Fatal("windows unsupported")
	}
	if !r.GameRunning() {
		t.Fatal("tasklist probe should detect amtrucks.exe")
	}
	if ext := r.PluginArtifactName(); ext != "ats_codriver.dll" {
		t.Fatalf("artifact=%q", ext)
	}
	if p, err := r.PluginInstallPath("C:\\ATS"); err != nil || p != "C:\\ATS\\bin\\win_x64\\plugins\\ats_codriver.dll" {
		t.Fatalf("plugin=%q err=%v", p, err)
	}
}
