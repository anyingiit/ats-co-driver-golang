package platform

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
)

// PiperLengthScale maps the -10..10 voice rate to Piper --length_scale.
func PiperLengthScale(rate float64) float64 {
	return math.Round((1-rate*0.04)*100) / 100
}

// PiperArgs returns the arguments for one Piper invocation.
func PiperArgs(modelPath, outDir string, lengthScale float64) []string {
	return []string{"--model", modelPath, "--output_dir", outDir,
		"--length_scale", strconv.FormatFloat(lengthScale, 'f', -1, 64), "--quiet"}
}

// PiperModels lists available .onnx models in dir (REQ-PLAT-PIPE-002).
func PiperModels(piperExe, voiceDir string) []string {
	if _, err := os.Stat(piperExe); err != nil {
		return nil
	}
	entries, err := os.ReadDir(voiceDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".onnx") {
			out = append(out, strings.TrimSuffix(name, ".onnx"))
		}
	}
	return out
}

// WavInfo parses the RIFF header and returns duration in milliseconds.
func WavInfo(data []byte) (durationMS int, dataLen, byteRate int) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return 0, 0, 0
	}
	off := 12
	for off+8 <= len(data) {
		id := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		body := off + 8
		if id == "fmt " && body+16 <= len(data) {
			byteRate = int(binary.LittleEndian.Uint32(data[body+8 : body+12]))
		}
		if id == "data" {
			n := size
			if body+n > len(data) {
				n = len(data) - body
			}
			dataLen = n
			if byteRate > 0 {
				durationMS = int(math.Round(float64(n) / float64(byteRate) * 1000))
			}
			return
		}
		off = body + size + size%2
	}
	return 0, 0, byteRate
}

// ScaleWavPCM scales 16-bit PCM samples (REQ-PLAT-PIPE-009).
func ScaleWavPCM(data []byte, volumePct float64) []byte {
	k := math.Max(0, math.Min(1.5, volumePct/100))
	out := append([]byte(nil), data...)
	if k == 1 {
		return out
	}
	duration, dataLen, _ := WavInfo(out)
	_ = duration
	start := -1
	off := 12
	for off+8 <= len(out) {
		id := string(out[off : off+4])
		size := int(binary.LittleEndian.Uint32(out[off+4 : off+8]))
		body := off + 8
		if id == "data" {
			start = body
			break
		}
		off = body + size + size%2
	}
	if start < 0 || dataLen == 0 {
		return out
	}
	end := start + dataLen
	if end > len(out) {
		end = len(out)
	}
	for i := start; i+1 < end; i += 2 {
		s := int16(binary.LittleEndian.Uint16(out[i : i+2]))
		v := int(math.Round(float64(s) * k))
		if v > 32767 {
			v = 32767
		}
		if v < -32768 {
			v = -32768
		}
		binary.LittleEndian.PutUint16(out[i:i+2], uint16(int16(v)))
	}
	return out
}

// SayVoice is one parsed system voice from "say -v ?".
type SayVoice struct{ Name, Locale string }

// ParseSayVoices parses the macOS "say -v ?" output.
func ParseSayVoices(out string) []SayVoice {
	var voices []SayVoice
	for _, line := range strings.Split(out, "\n") {
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		locale := fields[len(fields)-1]
		if !strings.Contains(locale, "_") && !strings.Contains(locale, "-") {
			continue
		}
		name := strings.Join(fields[:len(fields)-1], " ")
		voices = append(voices, SayVoice{Name: name, Locale: locale})
	}
	return voices
}

// SayRateWPM maps the voice rate to words per minute.
func SayRateWPM(rate float64) int { return int(math.Round(160 + rate*15)) }

// SayArgs returns argv for say synthesis (with/without voice selection).
func SayArgs(voice string, rate float64, outFile, text string) []string {
	args := []string{}
	if voice != "" {
		args = append(args, "-v", voice)
	}
	args = append(args, "-r", strconv.Itoa(SayRateWPM(rate)), "-o", outFile, "--", text)
	return args
}

// AfplayVolume clamps the volume to 0..100 and formats it with 2 decimals.
func AfplayVolume(volume float64) string {
	v := math.Max(0, math.Min(100, volume)) / 100
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// AfplayArgs returns argv for afplay.
func AfplayArgs(volume float64, file string) []string {
	return []string{"-v", AfplayVolume(volume), file}
}

// VoiceSelection is the result of picking a configured voice.
type VoiceSelection struct{ Kind, Name string }

// SelectVoice resolves "Piper: <model>" / system voice / best available.
func SelectVoice(pcVoice string, piperModels, systemVoices []string) VoiceSelection {
	if strings.HasPrefix(pcVoice, "Piper: ") {
		model := strings.TrimPrefix(pcVoice, "Piper: ")
		for _, m := range piperModels {
			if m == model {
				return VoiceSelection{Kind: "piper", Name: model}
			}
		}
	}
	if pcVoice != "" && !strings.HasPrefix(pcVoice, "Piper: ") {
		return VoiceSelection{Kind: "system", Name: pcVoice}
	}
	if len(piperModels) > 0 {
		return VoiceSelection{Kind: "piper", Name: piperModels[0]}
	}
	if len(systemVoices) > 0 {
		return VoiceSelection{Kind: "system", Name: systemVoices[0]}
	}
	return VoiceSelection{}
}

// PowerShellScript is the persistent System.Speech script (REQ-PLAT-WIN-003).
const PowerShellScript = "Add-Type -AssemblyName System.Speech\n" +
	"$s = New-Object System.Speech.Synthesis.SpeechSynthesizer\n" +
	"while (($line = [Console]::In.ReadLine()) -ne $null) { $m = $line | ConvertFrom-Json; $s.SpeakAsync([string]$m.text) }"

// PowerShellArgs returns the argv for the persistent PowerShell host.
func PowerShellArgs() []string {
	return []string{"-NoProfile", "-NonInteractive", "-Command", PowerShellScript}
}

// WinVoiceCommand is one JSONL command for the PowerShell host.
func WinCommandJSON(fields map[string]any) string {
	b, _ := json.Marshal(fields)
	return string(b)
}

// WinSpeakJSON builds the speak command JSON.
func WinSpeakJSON(text string, urgent bool, rate, volume float64, voice string) string {
	m := map[string]any{"text": text, "urgent": urgent, "rate": rate, "volume": volume}
	if voice != "" {
		m["voice"] = voice
	}
	return WinCommandJSON(m)
}

// WinVoicesSplit parses the PowerShell voices output line.
func WinVoicesSplit(out string) []string {
	out = strings.TrimSpace(out)
	if out == "" {
		return nil
	}
	var voices []string
	for _, v := range strings.Split(out, "|") {
		if strings.TrimSpace(v) != "" {
			voices = append(voices, strings.TrimSpace(v))
		}
	}
	return voices
}

// PcTts is the minimal PC voice facade used by the launcher.
type PcTts struct {
	Models  func() []string
	Voices  func() []string
	SpeakFn func(text string, urgent bool, rate, volume float64, voice string) error
	log     func(string, ...any)
}

// TTSConfig configures CreatePcTts; tests inject fakes.
type TTSConfig struct {
	Models func() []string
	Voices func() []string
	Speak  func(text string, urgent bool, rate, volume float64, voice string) error
	Log    func(string, ...any)
}

// CreatePcTts builds a PcTts facade (REQ-PLAT-FACTORY-001).
func CreatePcTts(cfg TTSConfig) *PcTts {
	log := cfg.Log
	if log == nil {
		log = func(string, ...any) {}
	}
	return &PcTts{Models: cfg.Models, Voices: cfg.Voices, SpeakFn: cfg.Speak, log: log}
}

// ListVoices returns piper models prefixed with "Piper: " plus system voices.
func (t *PcTts) ListVoices() []string {
	var out []string
	if t.Models != nil {
		for _, m := range t.Models() {
			out = append(out, "Piper: "+m)
		}
	}
	if t.Voices != nil {
		out = append(out, t.Voices()...)
	}
	return out
}

// RefreshVoices is a no-op on the fake facade; real engines refresh their list.
func (t *PcTts) RefreshVoices() {
	if t.Voices != nil {
		_ = t.Voices()
	}
}

// Speak dispatches to the configured sink.
func (t *PcTts) Speak(text string, urgent bool, prefs VoicePrefs) error {
	if t.SpeakFn == nil {
		return nil
	}
	sel := SelectVoice(prefs.PcVoice, t.ModelsOrNil(), t.VoicesOrNil())
	voice := sel.Name
	if t.SpeakFn == nil {
		return nil
	}
	return t.SpeakFn(text, urgent, prefs.Rate, prefs.Volume, voice)
}

func (t *PcTts) ModelsOrNil() []string {
	if t.Models == nil {
		return nil
	}
	return t.Models()
}
func (t *PcTts) VoicesOrNil() []string {
	if t.Voices == nil {
		return nil
	}
	return t.Voices()
}

// VoicePrefs mirrors the settings voice object fields needed by the platform.
type VoicePrefs struct {
	PcVoice string
	Rate    float64
	Volume  float64
}
