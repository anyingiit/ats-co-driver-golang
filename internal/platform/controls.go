package platform

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// PluginMixNames is the ordered 53-mix table (REQ-PLAT-CTRL-005).
var PluginMixNames = []string{
	"engine", "engineelect", "ignitionon", "ignitionoff", "ignitionstrt",
	"light", "lighton", "lightoff", "lightpark", "hblight",
	"lblinker", "rblinker", "flasher4way", "wipers", "wipersback",
	"wipers0", "wipers1", "wipers2", "wipers3", "wipers4",
	"cruiectrl", "cruiectrlinc", "cruiectrldec", "cruiectrlres", "parkingbrake",
	"handbrake", "horn", "airhorn", "beacon", "cabinlight",
	"parking_cams", "infotainment", "navmap", "cam1", "cam2",
	"cam3", "cam4", "cam5", "cam6", "camcycle",
	"radiotoggle", "radionext", "radioprev", "screenshot", "lwinopen",
	"lwinclose", "rwinopen", "rwinclose", "quickpark", "showmirrors",
	"activate", "radioup", "radiodown",
}

// IsPluginMixName reports whether name is one of the 53 mixes.
func IsPluginMixName(name string) bool {
	for _, m := range PluginMixNames {
		if m == name {
			return true
		}
	}
	return false
}

// ControlsPatchReport mirrors the interface contract.
type ControlsPatchReport struct {
	Fixed    int
	Profiles int
	Skipped  string // "" or "game-running"
}

// ControlsFiles discovers controls.sii files for the platform.
func (r *Runtime) ControlsFiles(gameDocs string) []string {
	names := []string{"controls.sii"}
	if r.IsMac() {
		names = []string{"controls.sii", "controls_osx.sii"}
	}
	var out []string
	for _, dir := range []string{"profiles", "steam_profiles"} {
		entries, err := os.ReadDir(filepath.Join(gameDocs, dir))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			for _, n := range names {
				p := filepath.Join(gameDocs, dir, e.Name(), n)
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

var controlsMixRe = regexp.MustCompile("(\"mix ([A-Za-z0-9_.]+) `)([^`]*)(`)")

// PatchControls appends semantic mix bindings to the given controls files.
func (r *Runtime) PatchControls(files []string, log func(string, ...any)) (ControlsPatchReport, error) {
	rep := ControlsPatchReport{}
	if log == nil {
		log = func(string, ...any) {}
	}
	if len(files) == 0 {
		return rep, nil
	}
	if r.GameRunning() {
		rep.Skipped = "game-running"
		rep.Profiles = len(files)
		return rep, nil
	}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			return rep, err
		}
		if !strings.HasPrefix(string(text), "SiiNunit") {
			continue
		}
		fixed := 0
		out := controlsMixRe.ReplaceAllStringFunc(string(text), func(m string) string {
			sub := controlsMixRe.FindStringSubmatch(m)
			name, expr := sub[2], sub[3]
			if !IsPluginMixName(name) || strings.Contains(expr, "semantical."+name+"?") {
				return m
			}
			fixed++
			trimmed := strings.TrimSpace(expr)
			if trimmed == "" {
				return sub[1] + "semantical." + name + "?0" + sub[4]
			}
			return sub[1] + trimmed + " | semantical." + name + "?0" + sub[4]
		})
		if fixed == 0 {
			continue
		}
		backup := f + ".codriver-backup"
		if _, err := os.Stat(backup); os.IsNotExist(err) {
			if err := os.WriteFile(backup, text, 0o644); err != nil {
				return rep, err
			}
		}
		if err := os.WriteFile(f, []byte(out), 0o644); err != nil {
			return rep, err
		}
		rep.Fixed += fixed
		rep.Profiles++
		log("controls: enabled", fixed, "dashboard buttons in", f)
	}
	return rep, nil
}
