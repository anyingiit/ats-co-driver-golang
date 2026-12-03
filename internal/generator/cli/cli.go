// Package cli implements the generator CLI entry contract (REQ-GEN-001..007).
package cli

import (
	"fmt"
	"io"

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

// canonicalizeArgs resolves P1 short-flag collisions per subcommand (-c/-d/-t/-h
// mean different things across commands). Long flags remain unambiguous.
func canonicalizeArgs(name string, args []string) []string {
	out := append([]string(nil), args...)
	for i, a := range out {
		switch name {
		case "graph":
			if a == "-c" {
				out[i] = "--check"
			}
			if a == "-d" {
				out[i] = "--demo"
			}
		case "map":
			if a == "-d" {
				out[i] = "--includeDebug"
			}
			if a == "-h" {
				out[i] = "--includeHidden"
			}
		case "roundabouts":
			if a == "-d" {
				out[i] = "--debug"
			}
		case "extra-labels":
			if a == "-t" {
				out[i] = "--meta"
			}
		}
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
	subArgs := canonicalizeArgs(spec.Name, args[1:])
	parsed, err := commands.Parse(subArgs)
	if err != nil {
		fmt.Fprintln(r.Err, err)
		return 1
	}
	if parsed.Flags["help"] == "true" {
		fmt.Fprintln(r.Out, spec.Description)
		fmt.Fprintln(r.Out, "Options:")
		fmt.Fprintln(r.Out, "  --help       Show help")
		fmt.Fprintln(r.Out, "  --version    Show version number")
		for _, f := range spec.Flags {
			short := f.Short
			if short == "" {
				short = "  "
			}
			fmt.Fprintf(r.Out, "  %-3s %-18s %s\n", short, f.Long, f.Help)
		}
		return 0
	}
	if err := spec.Run(parsed); err != nil {
		fmt.Fprintln(r.Err, err)
		return 1
	}
	return 0
}
