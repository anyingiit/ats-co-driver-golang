package platform

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func wavFixture(byteRate int, samples ...int16) []byte {
	data := make([]byte, len(samples)*2)
	for i, s := range samples {
		binary.LittleEndian.PutUint16(data[i*2:], uint16(s))
	}
	out := []byte("RIFF")
	out = append(out, make([]byte, 4)...)
	out = append(out, []byte("WAVE")...)
	out = append(out, []byte("fmt ")...)
	fmtSize := make([]byte, 4)
	binary.LittleEndian.PutUint32(fmtSize, 16)
	out = append(out, fmtSize...)
	fmtBody := make([]byte, 16)
	binary.LittleEndian.PutUint32(fmtBody[8:], uint32(byteRate))
	out = append(out, fmtBody...)
	out = append(out, []byte("data")...)
	size := make([]byte, 4)
	binary.LittleEndian.PutUint32(size, uint32(len(data)))
	out = append(out, size...)
	return append(out, data...)
}

func TestTCVoiceHelpers(t *testing.T) {
	if PiperLengthScale(0) != 1 || PiperLengthScale(10) != 0.6 {
		t.Fatal("PiperLengthScale")
	}
	if args := PiperArgs("/m", "/o", 0.9); len(args) != 7 || args[0] != "--model" {
		t.Fatalf("PiperArgs = %v", args)
	}
	dir := t.TempDir()
	if PiperModels("/missing/piper", dir) != nil {
		t.Fatal("missing piper exe")
	}
	exe := filepath.Join(dir, "piper")
	if err := os.WriteFile(exe, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if PiperModels(exe, filepath.Join(dir, "missing")) != nil {
		t.Fatal("missing voice dir")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.onnx"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if models := PiperModels(exe, dir); len(models) != 1 || models[0] != "a" {
		t.Fatalf("PiperModels = %v", models)
	}
	if ms, dl, br := WavInfo([]byte("short")); ms != 0 || dl != 0 || br != 0 {
		t.Fatal("short wav")
	}
	wav := wavFixture(1000, 100, -100)
	ms, dl, br := WavInfo(wav)
	if dl != 4 || br != 1000 || ms != 4 {
		t.Fatalf("WavInfo = %d %d %d", ms, dl, br)
	}
	if ms, _, _ := WavInfo(wavFixture(0, 1)); ms != 0 {
		t.Fatal("zero byte rate")
	}
	if got := ScaleWavPCM(wav, 100); len(got) != len(wav) {
		t.Fatal("volume 100 changed wav")
	}
	scaled := ScaleWavPCM(wav, 50)
	if binary.LittleEndian.Uint16(scaled[len(scaled)-4:]) != uint16(50) {
		t.Fatalf("scaled = %v", scaled[len(scaled)-4:])
	}
	if got := ScaleWavPCM([]byte("bad"), 50); string(got) != "bad" {
		t.Fatal("bad wav scaled")
	}
	if got := ScaleWavPCM(wavFixture(1000), 200); len(got) == 0 {
		t.Fatal("clamped volume")
	}
	if SayRateWPM(0) != 160 || SayRateWPM(2) != 190 {
		t.Fatal("SayRateWPM")
	}
	if args := SayArgs("", 0, "o", "t"); len(args) != 6 || args[0] != "-r" {
		t.Fatalf("SayArgs no voice = %v", args)
	}
	if args := SayArgs("V", 1, "o", "t"); len(args) != 8 || args[0] != "-v" {
		t.Fatalf("SayArgs voice = %v", args)
	}
	if AfplayVolume(-1) != "0.00" || AfplayVolume(150) != "1.00" || AfplayVolume(50) != "0.50" {
		t.Fatal("AfplayVolume")
	}
	if args := AfplayArgs(50, "f"); len(args) != 3 || args[1] != "0.50" {
		t.Fatalf("AfplayArgs = %v", args)
	}
}

func TestPCVoiceHelpers(t *testing.T) {
	cases := []struct {
		pc      string
		models  []string
		systems []string
		kind    string
		name    string
	}{
		{"Piper: a", []string{"a", "b"}, nil, "piper", "a"},
		{"Piper: z", []string{"a"}, []string{"s"}, "piper", "a"},
		{"Alex", []string{"a"}, nil, "system", "Alex"},
		{"", []string{"a"}, []string{"s"}, "piper", "a"},
		{"", nil, []string{"s"}, "system", "s"},
		{"", nil, nil, "", ""},
	}
	for _, tc := range cases {
		got := SelectVoice(tc.pc, tc.models, tc.systems)
		if got.Kind != tc.kind || got.Name != tc.name {
			t.Errorf("SelectVoice(%q) = %+v", tc.pc, got)
		}
	}
	if got := strings.Join(PowerShellArgs(), " "); !strings.Contains(got, "System.Speech") {
		t.Fatal("PowerShellArgs")
	}
	if got := WinVoicesSplit(" a | b || "); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("WinVoicesSplit = %v", got)
	}
	if WinVoicesSplit("  ") != nil {
		t.Fatal("empty WinVoicesSplit")
	}
	if got := WinSpeakJSON("hi", true, 1, 50, "v"); !strings.Contains(got, `"voice":"v"`) {
		t.Fatalf("WinSpeakJSON = %s", got)
	}
	if got := WinSpeakJSON("hi", false, 1, 50, ""); strings.Contains(got, "voice") {
		t.Fatalf("WinSpeakJSON no voice = %s", got)
	}
	tts := CreatePcTts(TTSConfig{
		Models: func() []string { return []string{"m"} },
		Voices: func() []string { return []string{"v"} },
	})
	if got := tts.ListVoices(); len(got) != 2 || got[0] != "Piper: m" || got[1] != "v" {
		t.Fatalf("ListVoices = %v", got)
	}
	if got := (&PcTts{}).ListVoices(); len(got) != 0 {
		t.Fatal("empty ListVoices")
	}
	tts.RefreshVoices()
	(&PcTts{}).RefreshVoices()
	if got := tts.ModelsOrNil(); len(got) != 1 {
		t.Fatal("ModelsOrNil")
	}
	if got := tts.VoicesOrNil(); len(got) != 1 {
		t.Fatal("VoicesOrNil")
	}
	if got := (&PcTts{}).ModelsOrNil(); got != nil {
		t.Fatal("nil ModelsOrNil")
	}
	if got := (&PcTts{}).VoicesOrNil(); got != nil {
		t.Fatal("nil VoicesOrNil")
	}
	if err := (&PcTts{}).Speak("x", false, VoicePrefs{}); err != nil {
		t.Fatal(err)
	}
	var spoken string
	sp := CreatePcTts(TTSConfig{Speak: func(text string, _ bool, _, _ float64, voice string) error {
		spoken = voice + ":" + text
		return nil
	}, Models: func() []string { return []string{"m"} }})
	if err := sp.Speak("hello", false, VoicePrefs{}); err != nil || spoken != "m:hello" {
		t.Fatalf("Speak = %q %v", spoken, err)
	}
}
