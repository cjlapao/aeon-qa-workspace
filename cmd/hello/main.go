// Command hello prints a greeting, optionally personalized with the --name flag.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// greet returns the greeting line for a name: plain "hello" when name is
// empty (flag absent or explicitly ""), "hello <name>" otherwise.
func greet(name string) string {
	if name == "" {
		return "hello"
	}
	return "hello " + name
}

// run writes the greeting for name to w and returns the process exit code.
// All behaviour lives here, with the writer injected, so the tests can drive
// it without starting the compiled binary.
func run(w io.Writer, name string) int {
	if _, err := fmt.Fprintln(w, greet(name)); err != nil {
		return 1
	}
	return 0
}

// runCLI parses args[1:] for the --name flag, writes the greeting for the
// parsed name to stdout, and reports the process exit code through exitFn.
// It takes the exit function as a parameter so tests can call it without
// terminating the test process.
func runCLI(args []string, stdout io.Writer, exitFn func(int)) {
	fs := flag.NewFlagSet("hello", flag.ContinueOnError)
	name := fs.String("name", "", "name to greet (optional)")
	if err := fs.Parse(args[1:]); err != nil {
		exitFn(2)
		return
	}
	exitFn(run(stdout, *name))
}

func main() {
	runCLI(os.Args, os.Stdout, os.Exit)
}
