package launcher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var scsFileRe = regexp.MustCompile("^(base_map|base|def|version|core|locale)\\.scs$|^dlc_.*\\.scs$")

// Fingerprint hashes the game map files (name|size|mtimeMs, sorted, 16 hex).
//
// mtimeMs is the legacy JS stat.mtimeMs float (seconds*1000 + nanos/1e6,
// interpolated with `${st.mtimeMs}` in launcher.ts) - REQ-LAUNCH-MAP-001.
// FormatFloat('f', -1) produces the same shortest round-trip decimal that JS
// Number#toString emits for these magnitudes, so existing P1 stamps match
// (P5 reference game dir: 27ca33457c2ac10c).
func Fingerprint(gameDir string) (string, error) {
	entries, err := os.ReadDir(gameDir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && scsFileRe.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		st, err := os.Stat(filepath.Join(gameDir, n))
		if err != nil {
			return "", err
		}
		mod := st.ModTime()
		mtimeMs := float64(mod.Unix())*1000 + float64(mod.Nanosecond())/1e6
		fmt.Fprintf(h, "%s|%d|%s\n", n, st.Size(), strconv.FormatFloat(mtimeMs, 'f', -1, 64))
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// Stamp is the map stamp file.
type Stamp struct {
	Fingerprint string
	Builder     string
}

// Progress is the map build progress file.
type Progress struct {
	Fingerprint string
	Phases      []string
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
func writeFileJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// MapReady reports whether the map is built for this game fingerprint.
func MapReady(mapDir, gameDir, builder string) (bool, string) {
	fp, err := Fingerprint(gameDir)
	if err != nil {
		return false, ""
	}
	var st Stamp
	if err := readJSON(filepath.Join(mapDir, "stamp.json"), &st); err != nil {
		return false, fp
	}
	if st.Fingerprint != fp {
		return false, fp
	}
	// The builder version participates in the stamp: a generator change (road
	// chaining, geoJSON shape) must invalidate an existing map instead of being
	// silently served as "Up to date" from the previous build.
	if builder != "" && st.Builder != builder {
		return false, fp
	}
	if _, err := os.Stat(filepath.Join(mapDir, "gen", "usa-map.geojson")); err != nil {
		return false, fp
	}
	if _, err := os.Stat(filepath.Join(mapDir, "parser", "usa-graph.json")); err != nil {
		return false, fp
	}
	return true, fp
}

// Phase is one map build phase.
type Phase struct {
	Label  string
	Share  float64
	Text   string
	Script string
	Args   []string
}

// MapBuildDeps are the injected dependencies of BuildMap.
type MapBuildDeps struct {
	MapDir    string
	GameDir   string
	ParserDir string
	GenDir    string
	SpriteDir string
	Builder   string
	RunTool   func(ctx context.Context, script string, args []string, onLine func(string)) error
	OnPhase   func(label string, startShare float64, text string)
	Now       func() time.Time
	Log       func(string, ...any)
}

// BuildMap runs the four incremental build phases.
func BuildMap(ctx context.Context, d MapBuildDeps) error {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = func(string, ...any) {}
	}
	parserDir := d.ParserDir
	if parserDir == "" {
		parserDir = filepath.Join(d.MapDir, "parser")
	}
	genDir := d.GenDir
	if genDir == "" {
		genDir = filepath.Join(d.MapDir, "gen")
	}
	spriteDir := d.SpriteDir
	if spriteDir == "" {
		spriteDir = filepath.Join(d.MapDir, "sprites")
	}
	progressFile := filepath.Join(d.MapDir, "progress.json")
	stampFile := filepath.Join(d.MapDir, "stamp.json")
	fp, err := Fingerprint(d.GameDir)
	if err != nil {
		return &MapBuildError{Label: "fingerprint", Err: err}
	}
	var finished []string
	var pr Progress
	if err := readJSON(progressFile, &pr); err == nil && pr.Fingerprint == fp {
		finished = pr.Phases
	}
	if len(finished) == 0 {
		for _, dir := range []string{parserDir, genDir, spriteDir} {
			_ = os.RemoveAll(dir)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
	}
	phases := []Phase{
		{Label: "parse", Share: 0.55, Text: "Reading your game files (the longest part)", Script: "parser", Args: []string{"-i", d.GameDir, "-o", parserDir}},
		{Label: "graph", Share: 0.20, Text: "Building the road network", Script: "generator", Args: []string{"graph", "-m", "usa", "-i", parserDir, "-o", genDir}},
		{Label: "map", Share: 0.17, Text: "Drawing the map", Script: "generator", Args: []string{"map", "-m", "usa", "-i", parserDir, "-o", genDir, "--type", "geojson"}},
		{Label: "icons", Share: 0.08, Text: "Cutting map icons", Script: "generator", Args: []string{"spritesheet", "-m", "usa", "-i", parserDir, "-o", spriteDir}},
	}
	start := d.Now()
	for _, ph := range phases {
		skip := false
		for _, done := range finished {
			if done == ph.Label {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		if d.OnPhase != nil {
			d.OnPhase(ph.Label, 0, ph.Text)
		}
		if d.RunTool == nil {
			return errors.New("no tool runner")
		}
		if err := d.RunTool(ctx, ph.Script, ph.Args, nil); err != nil {
			label := ph.Label
			if be, ok := err.(*MapBuildError); ok && be.Label != "" {
				label = be.Label
			}
			return &MapBuildError{Label: label, Err: err, LogFile: filepath.Join(d.MapDir, "logs", "map-"+ph.Label+".log")}
		}
		switch ph.Label {
		case "graph":
			src := filepath.Join(genDir, "usa-graph.json")
			dst := filepath.Join(parserDir, "usa-graph.json")
			if b, err := os.ReadFile(src); err == nil {
				if err := os.MkdirAll(parserDir, 0o755); err == nil {
					_ = os.WriteFile(dst, b, 0o644)
				}
			}
		case "map":
			_ = os.Rename(filepath.Join(genDir, "ats.geojson"), filepath.Join(genDir, "usa-map.geojson"))
		}
		finished = append(finished, ph.Label)
		_ = writeFileJSON(progressFile, Progress{Fingerprint: fp, Phases: finished})
	}
	_ = writeFileJSON(stampFile, Stamp{Fingerprint: fp, Builder: d.Builder})
	_ = start
	return nil
}

// MapBuildError carries the failed phase and log file for classification.
type MapBuildError struct {
	Label    string
	Err      error
	ExitCode int
	LogFile  string
}

func (e *MapBuildError) Error() string {
	if e.Err == nil {
		return e.Label + " failed"
	}
	return e.Label + " failed: " + e.Err.Error()
}
func (e *MapBuildError) Unwrap() error { return e.Err }

// ExplainFailure classifies a map build failure into a user-facing reason and
// a GitHub new-issue URL (REQ-LAUNCH-ERR).
func ExplainFailure(err error, gameDir string) (string, string) {
	label := ""
	var code int
	logFile := ""
	var be *MapBuildError
	if errors.As(err, &be) {
		label = be.Label
		code = be.ExitCode
		logFile = be.LogFile
	}
	tail := ""
	if logFile != "" {
		if b, rerr := os.ReadFile(logFile); rerr == nil {
			lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
			if len(lines) > 30 {
				lines = lines[len(lines)-30:]
			}
			tail = strings.Join(lines, "\n")
		}
	}
	phase := map[string]string{"parse": "Reading the game files", "graph": "Building the road network", "map": "Drawing the map", "icons": "Cutting map icons"}[label]
	if phase == "" {
		phase = "A step"
	}
	var reason string
	switch {
	case code == 134 || regexp.MustCompile("(?i)heap out of memory|allocation failed|ENOMEM").MatchString(tail):
		reason = "Not enough memory. Close the game, browsers and other big programs, then press Try again."
	case regexp.MustCompile("(?i)ENOSPC|no space left").MatchString(tail):
		reason = "The disk is full. Free a few GB on the system drive, then press Try again."
	case regexp.MustCompile("(?i)EPERM|EACCES|EBUSY").MatchString(tail):
		reason = "A file was locked or not allowed. Close the game, then press Try again."
	default:
		line := ""
		if tail != "" {
			ls := strings.Split(tail, "\n")
			for i := len(ls) - 1; i >= 0; i-- {
				if regexp.MustCompile("(?i)error|exception|cannot|failed|undefined").MatchString(ls[i]) {
					line = ls[i]
					break
				}
			}
		}
		if line == "" {
			line = err.Error()
		}
		reason = phase + " failed: " + strings.TrimSpace(line)
	}
	_ = gameDir
	title := "First start: " + phase + " failed"
	body := "**What happened:** " + reason
	url := "https://github.com/maxvel-coder/ats-co-driver/issues/new?title=" + urlEncode(title) + "&body=" + urlEncode(body)
	return reason, url
}

func urlEncode(s string) string {
	r := strings.NewReplacer("%", "%25", " ", "%20", "\n", "%0A", ":", "%3A", "/", "%2F", "?", "%3F", "&", "%26", "=", "%3D", "#", "%23", "\"", "%22")
	return r.Replace(s)
}
