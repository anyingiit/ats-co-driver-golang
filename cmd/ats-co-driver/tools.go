package main

// tools subcommand wiring: turns the P1 tool CLIs (REQ-PARSER-CLI/REQ-GEN) into
// the real Go implementations and bridges the launcher argv/output contract
// (short flags, legacy product file names) until the generator CLI port lands.

import (
	"fmt"
	"os"

	gencli "ats-co-driver/internal/generator/cli"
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
			pct = clampParserPct(pct)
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

// runGeneratorTool implements "tools generator <cmd>" (REQ-GEN-001..007).
// P1 short flags, spritesheet icons/ input and P1 output file names now live in
// internal/generator/commands, so the launcher env bridge is no longer needed
// for standalone or launcher invocations alike (thin helpers below kept for
// compatibility/coverage).
func clampParserPct(pct int) int {
	if pct > 100 {
		return 100
	}
	return pct
}

func runGeneratorTool(args []string) int {
	return gencli.New(stdoutW, stderrW).Run(args)
}
