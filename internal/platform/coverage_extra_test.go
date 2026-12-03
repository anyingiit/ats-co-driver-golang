package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/sys"
)

func siiLine(name, expr string) string {
	q := string(rune(34))
	tick := string(rune(96))
	return q + "mix " + name + " " + tick + expr + tick + q
}

func TestCovPluginAll(t *testing.T) {
	mac := covRT(KindDarwin, nil, &covExec{})
	win := covRT(KindWindows, nil, &covExec{})
	linux := covRT(KindLinux, nil, &covExec{})
	gameDir := t.TempDir()
	if mac.PluginArtifactName() != "ats_codriver.dylib" || win.PluginArtifactName() != "ats_codriver.dll" {
		t.Fatal("names")
	}
	if dir, err := linux.PluginInstallDir(gameDir); err != nil || !strings.Contains(dir, ".local") {
		t.Fatal("linux dir")
	}
	if p, err := linux.PluginInstallPath(gameDir); err != nil || !strings.HasSuffix(p, "ats_codriver.so") {
		t.Fatal("linux path")
	}
	if _, err := mac.PluginInstallDir(gameDir); err != nil {
		t.Fatal(err)
	}
	if _, err := win.PluginInstallDir(gameDir); err != nil {
		t.Fatal(err)
	}
	if _, err := FileSHA256(filepath.Join(t.TempDir(), "no")); err == nil {
		t.Fatal("sha")
	}
	if PluginUpToDate("a", "b") {
		t.Fatal("up to date missing")
	}
	src := filepath.Join(t.TempDir(), "p.dylib")
	covWrite(t, src, "abc")
	if _, _, err := mac.InstallPlugin(gameDir, filepath.Join(t.TempDir(), "src-missing"), nil); err == nil {
		t.Fatal("install missing src")
	}
	if state, _, err := mac.InstallPlugin(gameDir, src, nil); err != nil || state != PluginInstalled {
		t.Fatalf("install: %q %v", state, err)
	}
	if state, _, err := mac.InstallPlugin(gameDir, src, nil); err != nil || state != PluginUpToDateStatus {
		t.Fatalf("uptodate: %q %v", state, err)
	}
	bad := t.TempDir()
	binDir := filepath.Join(bad, "American Truck Simulator.app", "Contents", "MacOS")
	_ = os.MkdirAll(binDir, 0o755)
	_ = os.WriteFile(filepath.Join(binDir, "plugins"), []byte("x"), 0o644)
	if state, _, err := mac.InstallPlugin(bad, src, nil); err == nil || state != PluginFailed {
		t.Fatalf("mkdir err: %q %v", state, err)
	}
	ro := t.TempDir()
	roPlugins := filepath.Join(ro, "American Truck Simulator.app", "Contents", "MacOS", "plugins")
	_ = os.MkdirAll(roPlugins, 0o555)
	if _, _, err := mac.InstallPlugin(ro, src, nil); err == nil {
		_ = os.Chmod(roPlugins, 0o755)
		t.Fatal("copy permission error expected")
	}
	_ = os.Chmod(roPlugins, 0o755)
	if state, _, _ := mac.classifyPluginError(os.ErrPermission, gameDir, "/x", src, func(string, ...any) {}); state != PluginFailed {
		t.Fatalf("mac permission state: %q", state)
	}
	if state, _, _ := mac.classifyPluginError(errors.New("file is busy"), gameDir, "/x", src, nil); state != PluginBlocked {
		t.Fatalf("busy state: %q", state)
	}
	if state, _, _ := mac.classifyPluginError(errors.New("other"), gameDir, "/x", src, nil); state != PluginFailed {
		t.Fatalf("generic state: %q", state)
	}
	winElevFail := covRT(KindWindows, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "", 1, errors.New("x") }})
	if state, _, _ := winElevFail.classifyPluginError(os.ErrPermission, gameDir, "/dst", src, nil); state != PluginFailed {
		t.Fatalf("win elevate fail: %q", state)
	}
	dstElev := filepath.Join(t.TempDir(), "elev.dll")
	okElev := covRT(KindWindows, nil, &covExec{fn: func(string, ...string) (string, int, error) {
		b, _ := os.ReadFile(src)
		_ = os.WriteFile(dstElev, b, 0o644)
		return "", 0, nil
	}})
	if !okElev.tryElevatedCopy(dstElev, src, nil) {
		t.Fatal("elevated copy")
	}
	if winElevFail.tryElevatedCopy(filepath.Join(t.TempDir(), "z"), src, nil) {
		t.Fatal("elevated failure")
	}
	calls := 0
	finFail := covRT(KindDarwin, nil, &covExec{fn: func(string, ...string) (string, int, error) {
		calls++
		return "", 1, errors.New("x")
	}})
	if err := finFail.FinalizePluginInstall("/f", nil); err == nil {
		t.Fatal("finalize codesign error")
	}
	if calls != 2 {
		t.Fatalf("finalize calls: %d", calls)
	}
	if err := covRT(KindDarwin, nil, &covExec{}).FinalizePluginInstall("/f", nil); err != nil {
		t.Fatal(err)
	}
	if err := win.FinalizePluginInstall("/f", nil); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(filepath.Join(t.TempDir(), "no"), filepath.Join(t.TempDir(), "d")); err == nil {
		t.Fatal("copy missing")
	}
	if err := copyFile(src, t.TempDir()); err == nil {
		t.Fatal("copy to dir")
	}
	list := filepath.Join(t.TempDir(), "paths.txt")
	if err := mac.RememberPlugin(list, "/a"); err != nil {
		t.Fatal(err)
	}
	if err := mac.RememberPlugin(list, "/A"); err != nil {
		t.Fatal(err)
	}
	if err := mac.RememberPlugin(list, "/b"); err != nil {
		t.Fatal(err)
	}
	if paths, err := ReadPluginPaths(list); err != nil || len(paths) != 2 {
		t.Fatalf("paths: %v %v", paths, err)
	}
	if err := mac.RememberPlugin(t.TempDir(), "/a"); err == nil {
		t.Fatal("remember write error")
	}
	if _, err := ReadPluginPaths(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("read missing")
	}
	blank := filepath.Join(t.TempDir(), "blank.txt")
	covWrite(t, blank, string(rune(10))+" "+string(rune(10))+"/a"+string(rune(10)))
	if paths, err := ReadPluginPaths(blank); err != nil || len(paths) != 1 {
		t.Fatalf("blank paths: %v %v", paths, err)
	}
}

func TestCovControlsAll(t *testing.T) {
	mac := covRT(KindDarwin, nil, &covExec{})
	win := covRT(KindWindows, nil, &covExec{})
	gameDocs := t.TempDir()
	if mac.ControlsFiles(gameDocs) != nil {
		t.Fatal("missing dirs")
	}
	nl := string(rune(10))
	line := siiLine("engine", "a")
	line2 := siiLine("light", "")
	line3 := siiLine("nope", "b")
	profile := filepath.Join(gameDocs, "profiles", "p1", "controls.sii")
	covWrite(t, profile, "SiiNunit"+nl+line+nl+line2+nl+line3)
	covWrite(t, filepath.Join(gameDocs, "profiles", "p1", "controls_osx.sii"), "SiiNunit"+nl+line)
	covWrite(t, filepath.Join(gameDocs, "steam_profiles", "s1", "controls.sii"), "not-sii")
	files := mac.ControlsFiles(gameDocs)
	if len(files) != 3 {
		t.Fatalf("files: %v", files)
	}
	if rep, err := win.PatchControls([]string{filepath.Join(gameDocs, "steam_profiles", "s1", "controls.sii")}, nil); err != nil || rep.Profiles != 0 {
		t.Fatalf("non-sii: %+v %v", rep, err)
	}
	if _, err := mac.PatchControls([]string{filepath.Join(t.TempDir(), "no")}, nil); err == nil {
		t.Fatal("read error")
	}
	if rep, err := mac.PatchControls(nil, nil); err != nil || rep.Fixed != 0 {
		t.Fatalf("empty: %+v %v", rep, err)
	}
	covWrite(t, profile+".codriver-backup", "old")
	rep, err := mac.PatchControls([]string{profile}, nil)
	if err != nil || rep.Fixed == 0 || rep.Profiles != 1 {
		t.Fatalf("patch: %+v %v", rep, err)
	}
	data, _ := os.ReadFile(profile)
	if !strings.Contains(string(data), "semantical.engine") {
		t.Fatalf("patch output: %s", data)
	}
	if rep, err := mac.PatchControls([]string{profile}, nil); err != nil || rep.Fixed != 0 {
		t.Fatalf("idempotent: %+v %v", rep, err)
	}
	emptyFile := filepath.Join(t.TempDir(), "controls.sii")
	covWrite(t, emptyFile, "SiiNunit"+nl+line2)
	if rep, err := mac.PatchControls([]string{emptyFile}, nil); err != nil || rep.Fixed == 0 {
		t.Fatalf("empty expr: %+v %v", rep, err)
	}
	roDir := t.TempDir()
	roFile := filepath.Join(roDir, "controls.sii")
	covWrite(t, roFile, "SiiNunit"+nl+line)
	_ = os.Chmod(roDir, 0o555)
	if _, err := mac.PatchControls([]string{roFile}, nil); err == nil {
		t.Fatal("backup write error")
	}
	_ = os.Chmod(roDir, 0o755)
	busy := covRT(KindDarwin, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "1", 0, nil }})
	if rep, err := busy.PatchControls([]string{profile}, nil); err != nil || rep.Skipped != "game-running" {
		t.Fatalf("busy: %+v %v", rep, err)
	}
	if !IsPluginMixName("engine") || IsPluginMixName("nope") || len(PluginMixNames) != 53 {
		t.Fatal("mix table")
	}
}

func TestCovTTSAll(t *testing.T) {
	base := covRT(KindDarwin, nil, &covExec{})
	if PiperModels("/no/exe", "/no/dir") != nil {
		t.Fatal("missing piper")
	}
	prog := t.TempDir()
	exe := filepath.Join(prog, "piper")
	_ = os.WriteFile(exe, []byte("x"), 0o755)
	voiceDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(voiceDir, "amy.onnx"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(voiceDir, "other.txt"), []byte("x"), 0o644)
	if models := PiperModels(exe, voiceDir); len(models) != 1 || models[0] != "amy" {
		t.Fatalf("models: %v", models)
	}
	if dur, n, rate := WavInfo([]byte("short")); dur != 0 || n != 0 || rate != 0 {
		t.Fatal("short wav")
	}
	if dur, _, _ := WavInfo([]byte("NOPE12345678")); dur != 0 {
		t.Fatal("bad riff")
	}
	wav := covWav(16, 8000)
	if dur, n, rate := WavInfo(wav); dur <= 0 || n <= 0 || rate != 16000 {
		t.Fatalf("wav: %d %d %d", dur, n, rate)
	}
	if out := ScaleWavPCM(wav, 100); len(out) != len(wav) {
		t.Fatal("scale 100")
	}
	if out := ScaleWavPCM(wav, 200); string(out[:4]) != "RIFF" {
		t.Fatal("scale clamp")
	}
	if out := ScaleWavPCM([]byte("NOPE12345678"), 50); string(out) != "NOPE12345678" {
		t.Fatal("scale no data")
	}
	voices := ParseSayVoices("Samantha en_US # x" + string(rune(10)) + "bad" + string(rune(10)) + "alex en_GB" + string(rune(10)))
	if len(voices) != 2 {
		t.Fatalf("voices: %+v", voices)
	}
	if SayRateWPM(10) <= 0 {
		t.Fatal("wpm")
	}
	if args := SayArgs("v", 0, "/out", "hello"); args[len(args)-2] != "--" {
		t.Fatal("say args")
	}
	if AfplayVolume(-5) != "0.00" || AfplayVolume(500) != "1.00" {
		t.Fatal("afplay clamp")
	}
	if sel := SelectVoice("Piper: amy", []string{"amy"}, nil); sel.Kind != "piper" {
		t.Fatal("select piper")
	}
	if sel := SelectVoice("Samantha", []string{"amy"}, []string{"Samantha"}); sel.Kind != "system" {
		t.Fatal("select system explicit")
	}
	if sel := SelectVoice("Piper: missing", []string{"amy"}, []string{"Samantha"}); sel.Kind != "piper" || sel.Name != "amy" {
		t.Fatalf("select piper fallback: %+v", sel)
	}
	if sel := SelectVoice("", nil, []string{"Samantha"}); sel.Kind != "system" {
		t.Fatal("select system first")
	}
	if sel := SelectVoice("", nil, nil); sel.Kind != "" {
		t.Fatal("select empty")
	}
	if WinSpeakJSON("hi", false, 0, 50, "") == "" {
		t.Fatal("speak json")
	}
	if js := WinCommandJSON(map[string]any{"ch": make(chan int)}); js != "" {
		t.Fatal("json error")
	}
	if WinVoicesSplit("") != nil || len(WinVoicesSplit("A|B")) != 2 {
		t.Fatal("voices split")
	}
	tts := CreatePcTts(TTSConfig{})
	if tts.ModelsOrNil() != nil || tts.VoicesOrNil() != nil {
		t.Fatal("nil funcs")
	}
	tts.RefreshVoices()
	if tts.ListVoices() != nil {
		t.Fatal("empty list")
	}
	if err := tts.Speak("x", false, VoicePrefs{}); err != nil {
		t.Fatal(err)
	}
	tts2 := CreatePcTts(TTSConfig{
		Models: func() []string { return []string{"amy"} },
		Voices: func() []string { return []string{"Samantha"} },
		Speak:  func(string, bool, float64, float64, string) error { return nil },
	})
	tts2.RefreshVoices()
	if len(tts2.ListVoices()) != 2 {
		t.Fatal("tts list")
	}
	if err := tts2.Speak("hi", true, VoicePrefs{PcVoice: "Piper: amy", Rate: 0, Volume: 90}); err != nil {
		t.Fatal(err)
	}
	if base.PiperExePath("/p") == "" {
		t.Fatal("piper exe path")
	}
}

func covWav(samples, rate int) []byte {
	dataLen := samples * 2
	buf := make([]byte, 44+dataLen)
	copy(buf, "RIFF")
	buf[4] = byte(36 + dataLen)
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	buf[16] = 16
	buf[20] = 1
	buf[22] = 1
	put32cov(buf[24:], uint32(rate))
	put32cov(buf[28:], uint32(rate*2))
	buf[32] = 2
	buf[34] = 16
	copy(buf[36:], "data")
	put32cov(buf[40:], uint32(dataLen))
	for i := 0; i < samples; i++ {
		v := int16(1000)
		buf[44+i*2] = byte(uint16(v))
		buf[45+i*2] = byte(uint16(v) >> 8)
	}
	return buf
}

func put32cov(b []byte, v uint32) {
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
}

func TestCovOSExec(t *testing.T) {
	out, code, err := SysExec{Runner: sys.NewForTest(sys.KindDarwin, nil, nil).Ports().Exec}.Run("sh", "-c", "echo hi")
	if err != nil || code != 0 || out != "hi" {
		t.Fatalf("osExec success: %q %d %v", out, code, err)
	}
	_, code, err = SysExec{Runner: sys.NewForTest(sys.KindDarwin, nil, nil).Ports().Exec}.Run("sh", "-c", "exit 7")
	if err == nil || code != 7 {
		t.Fatalf("osExec exit: %d %v", code, err)
	}
	_, code, err = SysExec{Runner: sys.NewForTest(sys.KindDarwin, nil, nil).Ports().Exec}.Run("definitely-not-a-command-xyz")
	if err == nil || code == 0 {
		t.Fatalf("osExec missing: %d %v", code, err)
	}
}

func TestCovFinalPlatform(t *testing.T) {
	// New with defaults (kind/exec/home).
	r := New(Config{Kind: "", Env: nil})
	if r.Kind() == KindUnknown || r.Exec() == nil {
		t.Fatal("new defaults")
	}
	if r.EnsureSupported("x") != nil {
		t.Fatal("supported runtime")
	}
	// ProgramDir fallback via seam.
	old := osExecutable
	osExecutable = func() (string, error) { return "", errors.New("no exe") }
	if New(Config{Kind: KindDarwin}).ProgramDir() != "." {
		t.Fatal("program dir fallback")
	}
	osExecutable = old
	// Unknown kind paths + windows empty LOCALAPPDATA.
	if _, err := covRT(KindUnknown, nil, &covExec{}).UserDataDir(); err == nil {
		t.Fatal("unknown kind data dir")
	}
	if dir, err := covRT(KindWindows, nil, &covExec{}).UserDataDir(); err != nil || !strings.HasSuffix(dir, "Local/ATS Co-Driver") && !strings.HasSuffix(dir, "AppData/Local/ATS Co-Driver") {
		t.Fatalf("windows empty localappdata: %q %v", dir, err)
	}
	// Game dir guesses hit.
	mac := New(Config{Kind: KindDarwin, Home: t.TempDir(), Exec: &covExec{}, TempDir: t.TempDir(), ProgramDir: t.TempDir()})
	guess := mac.SteamGameDirGuesses()[0]
	covWrite(t, filepath.Join(guess, "base_map.scs"), "x")
	covWrite(t, filepath.Join(guess, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "x")
	if dir, ok := mac.FindGameDir("", nil, nil); !ok || dir != guess {
		t.Fatalf("guess find: %q %v", dir, ok)
	}
	// OpenFolderPlan on mac; Windows PiperExePath.
	if argv, err := mac.OpenFolderPlan("/x"); err != nil || argv[0] != "open" {
		t.Fatalf("mac folder plan: %v %v", argv, err)
	}
	if p := covRT(KindWindows, nil, &covExec{}).PiperExePath("/p"); !strings.HasSuffix(p, "piper.exe") {
		t.Fatalf("windows piper: %q", p)
	}
	// FileSHA256 on a directory (io.Copy error).
	if _, err := FileSHA256(t.TempDir()); err == nil {
		t.Fatal("sha dir")
	}
	// Linux InstallPlugin path error.
	if _, _, err := covRT(KindLinux, nil, &covExec{}).InstallPlugin(t.TempDir(), "x", nil); err == nil {
		t.Fatal("linux install")
	}
	// macOS finalize failure is logged but install still succeeds.
	macSrc := filepath.Join(t.TempDir(), "p.dylib")
	covWrite(t, macSrc, "x")
	badFinalize := covRT(KindDarwin, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "", 1, errors.New("codesign") }})
	if state, _, err := badFinalize.InstallPlugin(t.TempDir(), macSrc, nil); err != nil || state != PluginInstalled {
		t.Fatalf("finalize failure: %q %v", state, err)
	}
	// Windows elevated classify success (direct).
	dst := filepath.Join(t.TempDir(), "elev.dll")
	winOK := covRT(KindWindows, nil, &covExec{fn: func(string, ...string) (string, int, error) {
		b, _ := os.ReadFile(macSrc)
		_ = os.WriteFile(dst, b, 0o644)
		return "", 0, nil
	}})
	if state, _, err := winOK.classifyPluginError(os.ErrPermission, t.TempDir(), dst, macSrc, nil); err != nil || state != PluginInstalledElevated {
		t.Fatalf("elevated classify: %q %v", state, err)
	}
	// Controls: non-dir entry + final write error with existing backup.
	gameDocs := t.TempDir()
	_ = os.MkdirAll(filepath.Join(gameDocs, "profiles"), 0o755)
	covWrite(t, filepath.Join(gameDocs, "profiles", "afile"), "x")
	if mac.ControlsFiles(gameDocs) != nil {
		t.Fatal("non-dir entry")
	}
	profile := filepath.Join(gameDocs, "profiles", "p1", "controls.sii")
	nl := string(rune(10))
	covWrite(t, profile, "SiiNunit"+nl+siiLine("engine", "a"))
	covWrite(t, profile+".codriver-backup", "old")
	_ = os.Chmod(profile, 0o444)
	if _, err := mac.PatchControls([]string{profile}, nil); err == nil {
		t.Fatal("final write error")
	}
	_ = os.Chmod(profile, 0o644)
	// Piper models dir read error (exe exists, missing dir).
	exe := filepath.Join(t.TempDir(), "piper")
	_ = os.WriteFile(exe, []byte("x"), 0o755)
	if models := PiperModels(exe, filepath.Join(t.TempDir(), "missing")); models != nil {
		t.Fatal("models read error")
	}
	// WavInfo: no data chunk; truncated data chunk size.
	fmtOnly := make([]byte, 36)
	copy(fmtOnly[0:], "RIFF")
	copy(fmtOnly[8:], "WAVE")
	copy(fmtOnly[12:], "fmt ")
	fmtOnly[16] = 16
	copy(fmtOnly[20:], "data")
	if dur, n, _ := WavInfo(fmtOnly); dur != 0 || n != 0 {
		t.Fatalf("fmt only: %d %d", dur, n)
	}
	wav := covWav(4, 8000)
	wav[40] = 0xff
	wav[41] = 0x7f
	if dur, n, _ := WavInfo(wav); n != 8 || dur < 0 {
		t.Fatalf("truncated data: %d %d", dur, n)
	}
	// ScaleWavPCM clamp both ways + end clamp.
	clip := covWav(4, 8000)
	clip[44], clip[45] = 0xff, 0x7f
	clip[46], clip[47] = 0x00, 0x80
	scaled := ScaleWavPCM(clip, 150)
	if len(scaled) != len(clip) {
		t.Fatal("clip scaled")
	}
	truncWav := covWav(4, 8000)
	truncWav = truncWav[:len(truncWav)-2]
	if out := ScaleWavPCM(truncWav, 50); len(out) != len(truncWav) {
		t.Fatal("scale truncated")
	}
	// Say voices invalid locale line.
	if voices := ParseSayVoices("Voice EN" + nl); len(voices) != 0 {
		t.Fatalf("invalid locale: %+v", voices)
	}
	// Speak with nil SpeakFn but models supplied.
	noSink := CreatePcTts(TTSConfig{Models: func() []string { return []string{"amy"} }})
	if err := noSink.Speak("x", false, VoicePrefs{}); err != nil {
		t.Fatal(err)
	}
}

func TestCovFinalPlatformBranches(t *testing.T) {
	linux := covRT(KindLinux, nil, &covExec{})
	if argv, err := linux.OpenFolderPlan("/x"); err != nil || argv[0] != "xdg-open" {
		t.Fatal("linux folder plan must error")
	}
	if argv, err := linux.OpenBrowserPlan("/x"); err != nil || argv[0] != "xdg-open" {
		t.Fatal("linux browser plan must error")
	}
}
