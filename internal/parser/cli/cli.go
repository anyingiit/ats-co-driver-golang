package cli

import "fmt"

// Mode is the parser output mode (REQ-PARSER-CLI-004).
type Mode string

const (
	ModeDefs  Mode = "defs"
	ModeIcons Mode = "icons"
	ModeAll   Mode = "all"
)

// Options is the parsed CLI option set (REQ-PARSER-CLI-001..005).
type Options struct {
	InputDir   string
	OutputDir  string
	IncludeDlc bool
	Mode       Mode
	DryRun     bool
}

// ParseOptions parses parser CLI arguments without touching the filesystem.
func ParseOptions(args []string) (Options, []string) {
	o := Options{IncludeDlc: true, Mode: ModeAll}
	var errs []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-i", "--inputDir":
			i++
			if i >= len(args) {
				errs = append(errs, "-i/--inputDir requires a value")
				continue
			}
			o.InputDir = args[i]
		case "-o", "--outputDir":
			i++
			if i >= len(args) {
				errs = append(errs, "-o/--outputDir requires a value")
				continue
			}
			o.OutputDir = args[i]
		case "-m", "--mode":
			i++
			if i >= len(args) {
				errs = append(errs, "-m/--mode requires a value")
				continue
			}
			switch Mode(args[i]) {
			case ModeDefs, ModeIcons, ModeAll:
				o.Mode = Mode(args[i])
			default:
				errs = append(errs, fmt.Sprintf("invalid mode %q (choices: defs, icons, all)", args[i]))
			}
		case "--includeDlc":
			o.IncludeDlc = true
		case "--no-includeDlc":
			o.IncludeDlc = false
		case "--dryRun":
			o.DryRun = true
		default:
			errs = append(errs, fmt.Sprintf("unknown option %q", args[i]))
		}
	}
	if o.InputDir == "" {
		errs = append(errs, "missing required option -i/--inputDir")
	}
	if o.OutputDir == "" {
		errs = append(errs, "missing required option -o/--outputDir")
	}
	return o, errs
}

// ExpandHome expands a leading ~ (when followed by end, / or \) to home,
// mirroring the P1 untildify() coerce (REQ-PARSER-CLI-006). An empty home
// leaves the path unchanged.
func ExpandHome(p, home string) string {
	if home == "" || p == "" || p[0] != '~' {
		return p
	}
	if len(p) == 1 {
		return home
	}
	switch p[1] {
	case '/', '\\':
		return home + p[1:]
	}
	return p
}

// ExitCode returns the parser process exit code for an error list.
func ExitCode(errs []string) int {
	if len(errs) == 0 {
		return 0
	}
	return 1
}
