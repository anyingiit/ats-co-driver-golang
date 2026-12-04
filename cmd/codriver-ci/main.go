// Command codriver-ci runs the repository build/CI/gate scripts in Go.
//
// Every subcommand is a port of a script previously written in shell or Python
// (scripts/*.sh, tests/scripts/*.sh, tests/scripts/*.py, plugin-shim/*.sh,
// tests/plugin/**/build.sh). Those shell files are gone; this binary is the only entry point.
// exec this binary, so CI call sites and documentation keep working.
package main

import (
	"os"

	"ats-co-driver/internal/ci"
)

func main() { os.Exit(ci.Main(os.Args[1:], nil)) }
