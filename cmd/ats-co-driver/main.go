// Command ats-co-driver is the single product binary (ADR-013).
//
// P4-W0 skeleton: only subcommand dispatch, --help/--version and panic
// recovery are present. Product behavior (launcher/server/tools) is
// intentionally NOT implemented here; P3 tests remain RED.
package main

import (
	"fmt"
	"os"

	"ats-co-driver/internal/version"
)

func printUsage() {
	fmt.Println("ats-co-driver <command> [flags]")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  launcher            start the launcher (default when no command is given)")
	fmt.Println("  server              run the dashboard server")
	fmt.Println("  tools parser        run the map parser")
	fmt.Println("  tools generator     run the map generator (12 subcommands)")
	fmt.Println("  version             print version")
	fmt.Println("  help                print this help")
	fmt.Println("")
	fmt.Println("P4-W0 skeleton: subcommands are registered but not implemented.")
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "ats-co-driver: internal error: %v\n", r)
			code = 1
		}
	}()
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "", "help", "--help", "-h":
		printUsage()
		return 0
	case "version", "--version":
		fmt.Println(version.Version)
		return 0
	case "launcher", "server", "tools":
		fmt.Fprintf(os.Stderr, "ats-co-driver: %q is not implemented in the P4-W0 skeleton\n", cmd)
		return 2
	default:
		fmt.Fprintf(os.Stderr, "ats-co-driver: unknown command %q (see --help)\n", cmd)
		return 2
	}
}
