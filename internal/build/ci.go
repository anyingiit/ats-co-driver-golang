package build

import (
	"fmt"
	"regexp"
	"strings"
)

type CICell struct{ Platform, Arch, Runner, GoVersion string }

type CIMatrix struct{ Cells []CICell }

func DefaultCIMatrix() CIMatrix {
	return CIMatrix{Cells: []CICell{
		{Platform: "windows", Arch: "amd64", Runner: "windows-latest", GoVersion: "1.27.4"},
		{Platform: "macos", Arch: "arm64", Runner: "macos-14", GoVersion: "1.27.4"},
		{Platform: "linux", Arch: "amd64", Runner: "ubuntu-24.04", GoVersion: "1.27.4"},
	}}
}

func (m CIMatrix) Validate() error {
	if len(m.Cells) != 3 {
		return fmt.Errorf("%w: CI matrix needs 3 cells, got %d", ErrLayoutInvalid, len(m.Cells))
	}
	seen := map[string]bool{}
	for _, c := range m.Cells {
		if c.Runner == "" || c.GoVersion == "" {
			return fmt.Errorf("%w: incomplete CI cell", ErrLayoutInvalid)
		}
		key := c.Platform + "/" + c.Arch
		if seen[key] {
			return fmt.Errorf("%w: duplicate CI cell %s", ErrLayoutInvalid, key)
		}
		seen[key] = true
	}
	return nil
}

func ArtifactUploadName(platform, arch, runID string) string {
	return "codriver-" + platform + "-" + arch + "-" + runID
}

var pinRe = regexp.MustCompile("^[0-9]+\\.[0-9]+\\.[0-9]+$")

func ToolchainPins() map[string]string {
	return map[string]string{"go": "1.27.4", "inno": "7", "xcode": "16", "gcc": "13"}
}

func ValidateToolchainPins(pins map[string]string) error {
	g, ok := pins["go"]
	if !ok || !pinRe.MatchString(g) {
		return fmt.Errorf("%w: go pin missing/invalid", ErrLayoutInvalid)
	}
	if pins["go"] != "1.27.4" {
		return fmt.Errorf("%w: go pin %q want 1.27.4", ErrLayoutInvalid, pins["go"])
	}
	return nil
}

type RuntimeInputs struct{ GoVersion, AssetsSHA256, PluginSHA256 string }

func ValidateRuntimeInputs(r RuntimeInputs) error {
	if !pinRe.MatchString(r.GoVersion) {
		return fmt.Errorf("%w: go version %q", ErrLayoutInvalid, r.GoVersion)
	}
	if !hex64Re.MatchString(r.AssetsSHA256) || !hex64Re.MatchString(r.PluginSHA256) {
		return fmt.Errorf("%w: runtime sha256", ErrLayoutInvalid)
	}
	return nil
}

var pluginArchRe = regexp.MustCompile("^(x86_64|amd64)$")

func PlaceholderPlugin() []byte {
	return []byte("PLACEHOLDER - build src/plugin first (make -C src/plugin)\n")
}

func ValidatePluginArtifact(name, arch, fileType string) error {
	lower := strings.ToLower(name)
	if !(strings.HasSuffix(lower, ".dll") || strings.HasSuffix(lower, ".dylib") || strings.HasSuffix(lower, ".so") || strings.Contains(lower, "sidecar")) {
		return fmt.Errorf("%w: plugin name %q", ErrPluginArch, name)
	}
	if !pluginArchRe.MatchString(arch) {
		return fmt.Errorf("%w: arch %q", ErrPluginArch, arch)
	}
	if fileType != "" && fileType != "PE32+" && fileType != "Mach-O" && fileType != "ELF" && fileType != "executable" {
		return fmt.Errorf("%w: file type %q", ErrPluginArch, fileType)
	}
	return nil
}

var secretPatterns = []string{"password=", "passwd=", "token=", "secret=", "api_key=", "AKIA"}

func ScanSecrets(text string) []string {
	var out []string
	low := strings.ToLower(text)
	for _, p := range secretPatterns {
		if strings.Contains(low, strings.ToLower(p)) {
			out = append(out, p)
		}
	}
	return out
}

func ValidateNoSecrets(text string) error {
	if bad := ScanSecrets(text); len(bad) > 0 {
		return fmt.Errorf("%w: secrets in artifact/log: %s", ErrLayoutInvalid, strings.Join(bad, ", "))
	}
	return nil
}
