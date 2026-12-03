package main

// tools subcommand wiring: turns the P1 tool CLIs (REQ-PARSER-CLI/REQ-GEN) into
// the real Go implementations and bridges the launcher argv/output contract
// (short flags, legacy product file names) until the generator CLI port lands.

import (
	"fmt"
	"os"
	"path/filepath"

	gencli "ats-co-driver/internal/generator/cli"
	"ats-co-driver/internal/generator/commands"
	parsercli "ats-co-driver/internal/parser/cli"
	"ats-co-driver/internal/parser/pipeline"
)

// runParserTool implements "tools parser" (REQ-PARSER-CLI-001..015).
func runParserTool(args []string) int {
	if len(args) == 0 || hasArg(args, "--help") || hasArg(args, "-h") {
		fmt.Fprintln(stdoutW, parserHelp)
		return 0
	}
	opts, errs := parsercli.ParseOptions(args)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(stderrW, "parser:", e)
		}
		return parsercli.ExitCode(errs)
	}
	home, _ := os.UserHomeDir()
	opts.InputDir = parsercli.ExpandHome(opts.InputDir, home)
	opts.OutputDir = parsercli.ExpandHome(opts.OutputDir, home)
	_, err := pipeline.Run(pipeline.Options{
		InputDir:   opts.InputDir,
		OutputDir:  opts.OutputDir,
		Mode:       string(opts.Mode),
		IncludeDlc: opts.IncludeDlc,
		DryRun:     opts.DryRun,
		Progress: func(stage string, done, total int) {
			pct := 0
			if total > 0 {
				pct = done * 100 / total
			}
			if pct > 100 {
				pct = 100
			}
			fmt.Fprintf(stdoutW, "parser: %s %d%% (%d/%d)\n", stage, pct, done, total)
		},
		Log: func(format string, args ...any) {
			fmt.Fprintf(stdoutW, "parser: "+format+"\n", args...)
		},
	})
	if err != nil {
		fmt.Fprintln(stderrW, "parser:", err)
		return 1
	}
	if opts.DryRun {
		fmt.Fprintln(stdoutW, "dry run complete.")
		return 0
	}
	fmt.Fprintln(stdoutW, "done.")
	return 0
}

// runGeneratorTool implements "tools generator <cmd>" (REQ-GEN-001..007) with
// the launcher argv/output bridges described in bridgeGeneratorArgs.
func runGeneratorTool(args []string) int {
	if len(args) == 0 {
		return gencli.New(stdoutW, stderrW).Run(args)
	}
	launcherMode := getenv("CODRIVER_LAUNCHER_TOOLS") != ""
	sub := args[0]
	bridged := args[1:]
	if launcherMode {
		// Only the launcher gets the P1 argv/output bridge; the standalone
		// tools generator CLI keeps its documented P4 names (graph.json/map.geojson).
		bridged = bridgeGeneratorArgs(args[1:])
		if sub == "spritesheet" {
			bridged = bridgeSpritesheetInput(bridged)
		}
	}
	code := gencli.New(stdoutW, stderrW).Run(append([]string{sub}, bridged...))
	if code != 0 {
		return code
	}
	if launcherMode {
		finalizeGeneratorOutputs(sub, bridged)
	}
	return 0
}

// bridgeGeneratorArgs converts the P1 short flags used by the launcher
// (-m/-i/-o/-t and long *Dir aliases) to the --long flags the Go generator
// command parser understands.
func bridgeGeneratorArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-m", "--map":
			out = append(out, "--map", nextArg(args, i))
			i++
		case "-i", "--inputDir", "--input":
			out = append(out, "--input", nextArg(args, i))
			i++
		case "-o", "--outputDir", "--output":
			out = append(out, "--output", nextArg(args, i))
			i++
		case "-t", "--type":
			out = append(out, "--type", nextArg(args, i))
			i++
		default:
			out = append(out, a)
		}
	}
	return out
}

func nextArg(args []string, i int) string {
	if i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

// bridgeSpritesheetInput points spritesheet at <input>/icons when that exists:
// the launcher passes the parser output dir and P1 keeps the PNGs in icons/.
func bridgeSpritesheetInput(args []string) []string {
	out := append([]string(nil), args...)
	for i := 0; i+1 < len(out); i++ {
		if out[i] != "--input" {
			continue
		}
		candidate := filepath.Join(out[i+1], "icons")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			out[i+1] = candidate
		}
		break
	}
	return out
}

// finalizeGeneratorOutputs renames the generator artifacts to the P1 names the
// launcher map pipeline expects (REQ-LAUNCH-MAP-009): graph.json ->
// <map>-graph.json and map.geojson -> {ats,ets2}.geojson.
func finalizeGeneratorOutputs(sub string, args []string) {
	parsed, err := commands.Parse(args)
	if err != nil {
		return
	}
	outDir := parsed.OutDir()
	mapName := parsed.Flags["map"]
	if mapName == "" {
		mapName = "usa"
	}
	switch sub {
	case "graph":
		renameIfExists(filepath.Join(outDir, "graph.json"), filepath.Join(outDir, mapName+"-graph.json"))
	case "map":
		renameIfExists(filepath.Join(outDir, "map.geojson"), filepath.Join(outDir, generatorGamePrefix(mapName)+".geojson"))
	}
}

func generatorGamePrefix(mapName string) string {
	if mapName == "europe" {
		return "ets2"
	}
	return "ats"
}

func renameIfExists(from, to string) {
	if _, err := os.Stat(from); err != nil {
		return
	}
	_ = os.Rename(from, to)
}
