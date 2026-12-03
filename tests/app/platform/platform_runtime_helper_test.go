package platform_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/platform"
)

type execCall struct {
	name string
	args []string
}

type fakeExec struct {
	calls []execCall
	fn    func(name string, args ...string) (string, int, error)
}

func (f *fakeExec) Run(name string, args ...string) (string, int, error) {
	f.calls = append(f.calls, execCall{name: name, args: args})
	if f.fn != nil {
		return f.fn(name, args...)
	}
	return "", 0, nil
}

func newRuntime(t *testing.T, kind platform.Kind, env map[string]string, ex platform.Exec) *platform.Runtime {
	t.Helper()
	home := t.TempDir()
	tmp := t.TempDir()
	return platform.New(platform.Config{Kind: kind, Home: home, Env: env, Exec: ex, TempDir: tmp, ProgramDir: t.TempDir()})
}

func groupOf(reqID string) string {
	parts := strings.Split(reqID, "-")
	if len(parts) < 4 {
		return ""
	}
	return strings.Join(parts[2:len(parts)-1], "-")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func makeGameDir(t *testing.T, r *platform.Runtime) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "base_map.scs"), "scs")
	if r.IsMac() {
		writeFile(t, filepath.Join(dir, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "bin")
	} else {
		_ = os.MkdirAll(filepath.Join(dir, "bin", "win_x64"), 0o755)
	}
	return dir
}

func platformCase(t *testing.T, reqID, caseName string) {
	t.Helper()
	g := groupOf(reqID)
	switch g {
	case "FLAG", "RANGE":
		d := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
		w := newRuntime(t, platform.KindWindows, nil, &fakeExec{})
		l := newRuntime(t, platform.KindLinux, nil, &fakeExec{})
		if !d.Supported() || !w.Supported() {
			t.Fatal("darwin/windows must be supported")
		}
		// P6 matrix (ADR-031): macOS is the P5 baseline; Windows/Linux are P6 targets.
		for _, rt := range []*platform.Runtime{d, w, l} {
			if !rt.Supported() {
				t.Fatalf("%v must be supported by the P6 matrix", rt.Kind())
			}
			if err := rt.EnsureSupported("path"); err != nil {
				t.Fatalf("%v EnsureSupported: %v", rt.Kind(), err)
			}
		}
		if d.Kind() != platform.KindDarwin || w.Kind() != platform.KindWindows {
			t.Fatal("kind mismatch")
		}
		if d.Capabilities().ArtifactExtension != ".dylib" || w.Capabilities().ArtifactExtension != ".dll" || l.Capabilities().ArtifactExtension != ".so" {
			t.Fatalf("artifact extension matrix mismatch: %+v %+v %+v", d.Capabilities(), w.Capabilities(), l.Capabilities())
		}
		if d.Capabilities().SystemVoice != "macos-say" || w.Capabilities().SystemVoice != "windows-powershell" || l.Capabilities().SystemVoice != "linux-piper" {
			t.Fatalf("system voice matrix mismatch: %q %q %q", d.Capabilities().SystemVoice, w.Capabilities().SystemVoice, l.Capabilities().SystemVoice)
		}
		if newRuntime(t, platform.KindWindows, nil, &fakeExec{}).PluginListNewline() != "\r\n" || l.PluginListNewline() != "\n" {
			t.Fatal("newline matrix mismatch")
		}
		unknown := newRuntime(t, platform.KindUnknown, nil, &fakeExec{})
		if unknown.Supported() || unknown.EnsureSupported("path") == nil {
			t.Fatal("unknown kind must stay unsupported")
		}
		fallback := unknown.WithUnsupportedPolicy(platform.PolicyLegacyWindowsFallback)
		if err := fallback.EnsureSupported("path"); err != nil {
			t.Fatalf("fallback policy should allow: %v", err)
		}
	case "DIR":
		switch caseName {
		case "home_env_override":
			r := newRuntime(t, platform.KindDarwin, map[string]string{"CODRIVER_HOME": "/tmp/override"}, &fakeExec{})
			if dir, err := r.UserDataDir(); err != nil || dir != "/tmp/override" {
				t.Fatalf("override: %q %v", dir, err)
			}
		case "windows_localappdata":
			r := newRuntime(t, platform.KindWindows, map[string]string{"LOCALAPPDATA": "C:\\Local"}, &fakeExec{})
			dir, err := r.UserDataDir()
			if err != nil || !strings.HasSuffix(dir, "ATS Co-Driver") {
				t.Fatalf("windows user dir: %q %v", dir, err)
			}
		default:
			r := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
			dir, err := r.UserDataDir()
			if err != nil || !strings.Contains(dir, "Library/Application Support/ATS Co-Driver") {
				t.Fatalf("darwin user dir: %q %v", dir, err)
			}
			docs, err := r.DocumentsDir()
			if err != nil || !strings.HasSuffix(docs, "Documents") {
				t.Fatalf("documents: %q %v", docs, err)
			}
			gameDocs, err := r.DefaultGameDocs()
			if err != nil || !strings.HasSuffix(gameDocs, "American Truck Simulator") {
				t.Fatalf("game docs: %q %v", gameDocs, err)
			}
		}
		// P6 matrix (ADR-031): Linux paths are supported targets.
		l := newRuntime(t, platform.KindLinux, nil, &fakeExec{})
		if dir, err := l.UserDataDir(); err != nil || dir == "" {
			t.Fatalf("linux user dir (P6 matrix): %q %v", dir, err)
		}
		if docs, err := l.DocumentsDir(); err != nil || !strings.HasSuffix(docs, "Documents") {
			t.Fatalf("linux documents: %q %v", docs, err)
		}
		if gameDocs, err := l.DefaultGameDocs(); err != nil || !strings.HasSuffix(gameDocs, "American Truck Simulator") {
			t.Fatalf("linux game docs: %q %v", gameDocs, err)
		}
	case "GAME":
		r := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
		dir := makeGameDir(t, r)
		if !r.IsAtsDir(dir) || r.IsAtsDir("") || r.IsAtsDir(t.TempDir()) {
			t.Fatal("isAtsDir mismatch")
		}
		if len(r.SteamGameDirGuesses()) == 0 {
			t.Fatal("no guesses")
		}
		found, ok := r.FindGameDir(dir, nil, nil)
		if !ok || found != dir {
			t.Fatalf("saved lookup failed: %q %v", found, ok)
		}
		lookup := func() (string, bool) { return dir, true }
		if found, ok := r.FindGameDir("", lookup, nil); !ok || found != dir {
			t.Fatal("steam lookup failed")
		}
		if _, ok := r.FindGameDir("", nil, nil); ok {
			t.Fatal("missing dir should not be found")
		}
	case "PLUG":
		r := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
		gameDir := makeGameDir(t, r)
		src := filepath.Join(t.TempDir(), "ats_codriver.dylib")
		writeFile(t, src, "plugin-binary")
		if r.PluginArtifactName() != "ats_codriver.dylib" {
			t.Fatal("artifact name")
		}
		dst, err := r.PluginInstallPath(gameDir)
		if err != nil || !strings.HasSuffix(dst, "plugins/ats_codriver.dylib") {
			t.Fatalf("install path: %q %v", dst, err)
		}
		if platform.PluginUpToDate(dst, src) {
			t.Fatal("dst should not exist yet")
		}
		state, _, err := r.InstallPlugin(gameDir, src, nil)
		if err != nil || state != platform.PluginInstalled {
			t.Fatalf("install: %q %v", state, err)
		}
		if !platform.PluginUpToDate(dst, src) {
			t.Fatal("install mismatch")
		}
		if state, _, err := r.InstallPlugin(gameDir, src, nil); err != nil || state != platform.PluginUpToDateStatus {
			t.Fatalf("second install: %q %v", state, err)
		}
		list := filepath.Join(t.TempDir(), "plugin-paths.txt")
		if err := r.RememberPlugin(list, dst); err != nil {
			t.Fatal(err)
		}
		if err := r.RememberPlugin(list, strings.ToUpper(dst)); err != nil {
			t.Fatal(err)
		}
		paths, err := platform.ReadPluginPaths(list)
		if err != nil || len(paths) != 1 {
			t.Fatalf("plugin paths: %v %v", paths, err)
		}
	case "PROC":
		r := newRuntime(t, platform.KindDarwin, nil, &fakeExec{fn: func(name string, args ...string) (string, int, error) {
			return "123", 0, nil
		}})
		if !r.GameRunning() {
			t.Fatal("expected running")
		}
		notRunning := newRuntime(t, platform.KindWindows, nil, &fakeExec{fn: func(name string, args ...string) (string, int, error) {
			return "INFO: No tasks are running", 0, nil
		}})
		if notRunning.GameRunning() {
			t.Fatal("expected not running")
		}
	case "CTRL":
		r := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
		gameDocs := t.TempDir()
		profile := filepath.Join(gameDocs, "profiles", "p1", "controls.sii")
		writeFile(t, profile, "SiiNunit\n\"mix engine `a\"\n\"mix light `b\"")
		files := r.ControlsFiles(gameDocs)
		if len(files) != 1 {
			t.Fatalf("controls files: %v", files)
		}
		rep, err := r.PatchControls(files, nil)
		if err != nil || rep.Fixed == 0 || rep.Profiles != 1 {
			t.Fatalf("patch: %+v %v", rep, err)
		}
		data, _ := os.ReadFile(profile)
		if !strings.Contains(string(data), "semantical.engine?0") {
			t.Fatalf("semantical missing: %s", data)
		}
		if _, err := os.Stat(profile + ".codriver-backup"); err != nil {
			t.Fatal("backup missing")
		}
		busy := newRuntime(t, platform.KindDarwin, nil, &fakeExec{fn: func(string, ...string) (string, int, error) { return "1", 0, nil }})
		skip, err := busy.PatchControls(files, nil)
		if err != nil || skip.Skipped != "game-running" {
			t.Fatalf("busy patch: %+v %v", skip, err)
		}
		if !platform.IsPluginMixName("engine") || platform.IsPluginMixName("nope") || len(platform.PluginMixNames) != 53 {
			t.Fatal("mix table")
		}
	case "OPEN":
		d := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
		if argv, err := d.OpenBrowserPlan("http://x"); err != nil || len(argv) != 2 || argv[0] != "open" {
			t.Fatalf("browser plan: %v %v", argv, err)
		}
		no := newRuntime(t, platform.KindDarwin, map[string]string{"CODRIVER_NO_BROWSER": "1"}, &fakeExec{})
		if argv, err := no.OpenBrowserPlan("http://x"); err != nil || argv != nil {
			t.Fatalf("no browser: %v %v", argv, err)
		}
		w := newRuntime(t, platform.KindWindows, nil, &fakeExec{})
		if argv, err := w.OpenFolderPlan("C:\\x"); err != nil || len(argv) != 2 {
			t.Fatalf("folder plan: %v %v", argv, err)
		}
		// P6 matrix (ADR-031): Linux shell plans are supported targets.
		l := newRuntime(t, platform.KindLinux, nil, &fakeExec{})
		if argv, err := l.OpenBrowserPlan("x"); err != nil || len(argv) == 0 {
			t.Fatalf("linux browser plan (P6 matrix): %v %v", argv, err)
		}
		if argv, err := l.OpenFolderPlan("/tmp"); err != nil || len(argv) == 0 {
			t.Fatalf("linux folder plan (P6 matrix): %v %v", argv, err)
		}
	case "PIPER-EXE":
		r := newRuntime(t, platform.KindDarwin, nil, &fakeExec{})
		if p := r.PiperExePath("/p"); !strings.HasSuffix(p, "piper/piper") {
			t.Fatalf("piper path %q", p)
		}
		over := newRuntime(t, platform.KindDarwin, map[string]string{"CODRIVER_PIPER_EXE": "/custom/piper"}, &fakeExec{})
		if p := over.PiperExePath("/p"); p != "/custom/piper" {
			t.Fatalf("override %q", p)
		}
	case "PIPE":
		if got := platform.PiperLengthScale(0); got != 1 {
			t.Fatalf("scale 0: %v", got)
		}
		if got := platform.PiperLengthScale(10); got != 0.6 {
			t.Fatalf("scale 10: %v", got)
		}
		if args := platform.PiperArgs("/m.onnx", "/out", 0.8); len(args) == 0 || args[0] != "--model" {
			t.Fatalf("piper args: %v", args)
		}
		wav := makeWav(16, 8000)
		dur, _, _ := platform.WavInfo(wav)
		if dur <= 0 {
			t.Fatalf("wav duration %d", dur)
		}
		scaled := platform.ScaleWavPCM(wav, 200)
		if string(scaled[:4]) != "RIFF" {
			t.Fatal("scale must keep RIFF")
		}
		models := platform.PiperModels(filepath.Join(t.TempDir(), "missing"), t.TempDir())
		if len(models) != 0 {
			t.Fatal("missing piper should yield no models")
		}
	case "VOICE":
		voices := platform.ParseSayVoices("Samantha            en_US    # comment\nAlex                en_GB")
		if len(voices) != 2 || voices[0].Name != "Samantha" {
			t.Fatalf("say voices: %+v", voices)
		}
		sel := platform.SelectVoice("Piper: amy", []string{"amy"}, []string{"Samantha"})
		if sel.Kind != "piper" || sel.Name != "amy" {
			t.Fatalf("selection: %+v", sel)
		}
		if v := platform.AfplayVolume(150); v != "1.00" {
			t.Fatalf("afplay volume %q", v)
		}
	case "WIN":
		args := platform.PowerShellArgs()
		if len(args) < 4 || !strings.Contains(args[3], "System.Speech") {
			t.Fatalf("powershell args: %v", args)
		}
		js := platform.WinSpeakJSON("hi", true, 1, 90, "David")
		if !strings.Contains(js, "\"text\":\"hi\"") || !strings.Contains(js, "\"voice\":\"David\"") {
			t.Fatalf("speak json: %s", js)
		}
		if voices := platform.WinVoicesSplit("A|B|"); len(voices) != 2 {
			t.Fatalf("voices: %v", voices)
		}
	case "MAC":
		args := platform.SayArgs("Samantha", 0, "/tmp/a.aiff", "hello")
		if len(args) < 8 || args[0] != "-v" || args[len(args)-2] != "--" {
			t.Fatalf("say args: %v", args)
		}
		if args := platform.SayArgs("", 10, "/tmp/a.aiff", "hi"); args[0] != "-r" {
			t.Fatalf("say no voice: %v", args)
		}
		if af := platform.AfplayArgs(-20, "/tmp/a.aiff"); af[1] != "0.00" {
			t.Fatalf("afplay args: %v", af)
		}
	case "FACTORY":
		tts := platform.CreatePcTts(platform.TTSConfig{
			Models: func() []string { return []string{"amy"} },
			Voices: func() []string { return []string{"Samantha"} },
			Speak:  func(string, bool, float64, float64, string) error { return nil },
		})
		list := tts.ListVoices()
		if len(list) != 2 || list[0] != "Piper: amy" {
			t.Fatalf("tts voices: %v", list)
		}
		if err := tts.Speak("hi", false, platform.VoicePrefs{PcVoice: "Piper: amy", Rate: 0, Volume: 90}); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unhandled platform group %q (REQ %s)", g, reqID)
	}
}

func makeWav(samples int, rate int) []byte {
	dataLen := samples * 2
	buf := make([]byte, 44+dataLen)
	copy(buf[0:], "RIFF")
	buf[4] = byte(36 + dataLen)
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	buf[16] = 16
	buf[20] = 1
	buf[22] = 1
	put32(buf[24:], uint32(rate))
	put32(buf[28:], uint32(rate*2))
	buf[32] = 2
	buf[34] = 16
	copy(buf[36:], "data")
	put32(buf[40:], uint32(dataLen))
	for i := 0; i < samples; i++ {
		v := int16(1000)
		buf[44+i*2] = byte(uint16(v))
		buf[45+i*2] = byte(uint16(v) >> 8)
	}
	return buf
}

func put32(b []byte, v uint32) {
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
}
