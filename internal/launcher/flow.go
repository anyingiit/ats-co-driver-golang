package launcher

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

// FlowDeps injects every step of the first-run flow (REQ-LAUNCH-FLOW-004).
type FlowDeps struct {
	Status         *Status
	FindGame       func() (string, bool)
	WaitGameDir    func(ctx context.Context) (string, error)
	GameDocs       func() string
	InstallPlugin  func(gameDir string) (state, detail string)
	PatchControls  func(gameDocs string) (fixed, profiles int, skipped string, err error)
	BuildMap       func(ctx context.Context, gameDir string) error
	ExplainFailure func(err error, gameDir string) (reason, reportURL string)
	WaitRetry      func(ctx context.Context) error
	GetVoice       func(ctx context.Context) (state, detail string)
	Handoff        func(ctx context.Context) (exitCode int, err error)
	// Log receives legacy-style step log lines ("[game] ok <dir>"), including
	// the already-classified map failure line; nil disables step logging.
	Log func(line string)
	// MapDetail overrides the successful map-step detail; the launcher uses it
	// for "Up to date" vs "Built in <n> min" (REQ-LAUNCH-MAP-003/010).
	MapDetail func() string
}

// Run executes game -> plugin -> map -> voice -> server in order.
func (d *FlowDeps) Run(ctx context.Context) (int, error) {
	set := func(id string, st StepState, detail string) {
		if d.Status != nil {
			d.Status.SetStep(id, st, detail, nil)
		}
		// REQ-LAUNCH-STATE-002: only non-"run" transitions are logged.
		if st != StepRun && d.Log != nil {
			d.Log("[" + id + "] " + string(st) + " " + detail)
		}
	}

	set("game", StepRun, "Looking for the game in Steam...")
	gameDir := ""
	if d.FindGame != nil {
		if dir, ok := d.FindGame(); ok {
			gameDir = dir
		}
	}
	if gameDir == "" {
		if d.Status != nil {
			d.Status.SetNeedGameDir(true)
		}
		set("game", StepWarn, "Not found automatically, enter the game folder on this page")
		if d.WaitGameDir == nil {
			return 1, errors.New("no game dir waiter")
		}
		dir, err := d.WaitGameDir(ctx)
		if err != nil {
			return 1, err
		}
		gameDir = dir
		if d.Status != nil {
			d.Status.SetNeedGameDir(false)
		}
	}
	set("game", StepOK, gameDir)

	set("plugin", StepRun, "Checking…")
	if d.InstallPlugin != nil {
		state, detail := d.InstallPlugin(gameDir)
		st := StepOK
		switch state {
		case "blocked":
			st = StepWarn
		case "failed":
			st = StepFail
		case "skip":
			st = StepSkip
		}
		if d.GameDocs != nil && d.PatchControls != nil {
			gameDocs := d.GameDocs()
			fixed, profiles, skipped, err := d.PatchControls(gameDocs)
			if err != nil {
				detail += "; controls check failed: " + err.Error()
			} else if skipped == "game-running" && st == StepOK {
				detail += ". Close the game and start Co-Driver again once, so all dashboard buttons work"
			} else if fixed > 0 {
				suffix := " profile"
				if profiles > 1 {
					suffix = " profiles"
				}
				detail += ". Dashboard buttons enabled for " + itoa(fixed) + " controls (" + itoa(profiles) + suffix + ")"
			}
		}
		set("plugin", st, detail)
	} else {
		set("plugin", StepSkip, "Skipped (test run)")
	}

	for {
		set("map", StepRun, "Building the map...")
		var err error
		if d.BuildMap != nil {
			err = d.BuildMap(ctx, gameDir)
		}
		if err == nil {
			detail := "Up to date"
			if d.MapDetail != nil {
				if custom := d.MapDetail(); custom != "" {
					detail = custom
				}
			}
			set("map", StepOK, detail)
			break
		}
		reason, reportURL := "map build failed", ""
		if d.ExplainFailure != nil {
			reason, reportURL = d.ExplainFailure(err, gameDir)
		}
		if d.Log != nil {
			d.Log("map build failed: " + err.Error())
		}
		if d.Status != nil {
			d.Status.SetError(reason, reportURL)
		}
		set("map", StepFail, reason)
		if d.WaitRetry == nil {
			return 1, err
		}
		if werr := d.WaitRetry(ctx); werr != nil {
			return 1, werr
		}
		if d.Status != nil {
			d.Status.ClearError()
		}
	}

	voiceState, voiceDetail := "skip", "Skipped (test run)"
	if d.GetVoice != nil {
		voiceState, voiceDetail = d.GetVoice(ctx)
	}
	voiceStep := StepOK
	if voiceState == "warn" {
		voiceStep = StepWarn
	}
	set("voice", voiceStep, voiceDetail)

	set("server", StepRun, "Loading the map (about a minute)...")
	code := 0
	if d.Handoff != nil {
		var err error
		code, err = d.Handoff(ctx)
		if err != nil {
			return code, err
		}
	}
	set("server", StepOK, "Running")
	return code, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// Settings is the launcher.json schema.
type Settings struct {
	GameDir string
}

// ReadSettings reads launcher.json; missing/corrupt returns empty settings.
func ReadSettings(home string) Settings {
	var raw map[string]any
	if err := readJSON(filepath.Join(home, "launcher.json"), &raw); err != nil {
		return Settings{}
	}
	dir, _ := raw["gameDir"].(string)
	return Settings{GameDir: dir}
}

// WriteSettings persists {gameDir: dir} compactly.
func WriteSettings(home, gameDir string) error {
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	return writeFileJSON(filepath.Join(home, "launcher.json"), map[string]string{"gameDir": gameDir})
}

// LogLine formats a launcher log line (REQ-LAUNCH-HOME-002).
func LogLine(hhmmss string, args ...string) string {
	out := hhmmss
	for _, a := range args {
		out += " " + a
	}
	return out
}
