// Package cli implements the generator CLI entry contract (REQ-GEN-001..007).
package cli

import (
	"fmt"
	"io"
	"os"

	"ats-co-driver/internal/generator/commands"
)

// Runner is the top-level generator CLI.
type Runner struct {
	Out io.Writer
	Err io.Writer
}

// New returns a Runner bound to stdout/stderr.
func New(out, err io.Writer) *Runner { return &Runner{Out: out, Err: err} }

// Names returns the 12 registered subcommand names in registry order.
func Names() []string {
	specs := commands.All()
	out := make([]string, 0, len(specs))
	for _, s := range specs {
		out = append(out, s.Name)
	}
	return out
}

// Run dispatches args (without program name). Returns process exit code.
func (r *Runner) Run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(r.Err, "usage: ats-co-driver-generator <command> [options]")
		return 1
	}
	if args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		fmt.Fprintln(r.Out, "commands:")
		for _, n := range Names() {
			fmt.Fprintln(r.Out, "  "+n)
		}
		return 0
	}
	spec, ok := commands.Find(args[0])
	if !ok {
		fmt.Fprintf(r.Err, "unknown command %q\n", args[0])
		return 1
	}
	parsed, err := commands.Parse(args[1:])
	if err != nil {
		fmt.Fprintln(r.Err, err)
		return 2
	}
	if parsed.Flags["help"] == "true" {
		fmt.Fprintln(r.Out, spec.Description)
		return 0
	}
	if err := spec.Run(parsed); err != nil {
		fmt.Fprintln(r.Err, err)
		return 1
	}
	return 0
}

// Main runs the CLI with os.Args and exits with its code.
func Main() { os.Exit(New(os.Stdout, os.Stderr).Run(os.Args[1:])) }
