// Command hello prints a greeting and accepts one optional --name flag.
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
// The writer is injected so tests can drive it without starting the binary.
func run(w io.Writer, name string) int {
	if _, err := fmt.Fprintln(w, greet(name)); err != nil {
		return 1
	}
	return 0
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Exit))
}

// runCLI parses args with a "hello" FlagSet, writes the greeting for the
// --name flag to stdout, and returns the process exit code: 0 on success,
// 2 on a parse error, or whatever run returns for a write failure.
func runCLI(args []string, stdout io.Writer, exit func(int)) int {
	fs := flag.NewFlagSet("hello", flag.ContinueOnError)
	name := fs.String("name", "", "name to greet (optional)")
	if err := fs.Parse(args); err != nil {
		exit(2)
		return 2
	}
	return run(stdout, *name)
}
